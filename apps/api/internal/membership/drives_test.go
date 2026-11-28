package membership_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/membership"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/people"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/testapp"
)

func status(t *testing.T, a *testapp.App) membership.Status {
	t.Helper()
	r := a.Anonymous().Do("GET", "/api/v1/membership/status", nil)
	if r.Status() != 200 || r.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status: %d %v %s", r.Status(), r.Header(), r.Body())
	}
	var s membership.Status
	r.JSON(&s)
	return s
}

func TestDriveLifecycle(t *testing.T) {
	a := testapp.New(t)
	rev := a.As(a.Account(t, "reviewer@example.com"), membership.Review)

	if s := status(t, a); s.Open || s.Label != nil {
		t.Fatalf("no drive yet: %+v", s)
	}

	r := rev.Do("POST", "/api/v1/membership/drives", map[string]string{"label": "2026-27 intake"})
	var d membership.Drive
	r.JSON(&d)
	if r.Status() != 201 || d.Label != "2026-27 intake" || d.ClosedAt != nil || d.OpenedAt.IsZero() {
		t.Fatalf("open: %d %s", r.Status(), r.Body())
	}
	if s := status(t, a); !s.Open || s.Label == nil || *s.Label != "2026-27 intake" {
		t.Fatalf("status after open: %+v", s)
	}

	if r := rev.Do("POST", "/api/v1/membership/drives", map[string]string{"label": "second"}); r.Status() != 409 || r.ErrorCode() != "drive_already_open" {
		t.Fatalf("second open drive: %d %s", r.Status(), r.Body())
	}
	if r := rev.Do("POST", "/api/v1/membership/drives", map[string]string{"label": " "}); r.Status() != 422 {
		t.Fatalf("blank label: %d %s", r.Status(), r.Body())
	}

	r = rev.Do("POST", "/api/v1/membership/drives/"+d.ID+"/close", nil)
	var closed membership.Drive
	r.JSON(&closed)
	if r.Status() != 200 || closed.ClosedAt == nil {
		t.Fatalf("close: %d %s", r.Status(), r.Body())
	}
	if s := status(t, a); s.Open || s.Label != nil {
		t.Fatalf("status after close: %+v", s)
	}
	if r := rev.Do("POST", "/api/v1/membership/drives/"+d.ID+"/close", nil); r.Status() != 409 || r.ErrorCode() != "drive_closed" {
		t.Fatalf("close twice: %d %s", r.Status(), r.Body())
	}
	if r := rev.Do("POST", "/api/v1/membership/drives/not-an-id/close", nil); r.Status() != 404 {
		t.Fatalf("close unknown: %d", r.Status())
	}

	// A new drive can open once the last one closed; past drives are kept, newest first.
	if r := rev.Do("POST", "/api/v1/membership/drives", map[string]string{"label": "2027-28 intake"}); r.Status() != 201 {
		t.Fatalf("reopen: %d %s", r.Status(), r.Body())
	}
	var list []membership.Drive
	r = rev.Do("GET", "/api/v1/membership/drives", nil)
	r.JSON(&list)
	if r.Status() != 200 || len(list) != 2 || list[0].Label != "2027-28 intake" || list[0].ClosedAt != nil ||
		list[1].Label != "2026-27 intake" || list[1].ClosedAt == nil {
		t.Fatalf("list: %d %s", r.Status(), r.Body())
	}
}

func TestOneOpenDriveIsEnforcedByTheDatabase(t *testing.T) {
	a := testapp.New(t)
	a.Exec(t, `INSERT INTO membership_drives (label) VALUES ('a')`)
	if _, err := a.DB.SQL().ExecContext(t.Context(), `INSERT INTO membership_drives (label) VALUES ('b')`); err == nil {
		t.Fatal("a second open drive was stored")
	}
}

func TestDrivesNeedMembersReview(t *testing.T) {
	a := testapp.New(t)
	member := a.As(a.Account(t, "member@example.com"))
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/v1/membership/drives"},
		{"POST", "/api/v1/membership/drives"},
		{"POST", "/api/v1/membership/drives/00000000-0000-0000-0000-000000000000/close"},
	} {
		body := map[string]string{"label": "x"}
		if r := a.Anonymous().Do(c.method, c.path, body); r.Status() != 401 {
			t.Errorf("anonymous %s %s: %d", c.method, c.path, r.Status())
		}
		if r := member.Do(c.method, c.path, body); r.Status() != 403 {
			t.Errorf("member %s %s: %d", c.method, c.path, r.Status())
		}
	}
}

// The static /join page gets its option lists from the live status, so changing them needs no rebuild.
func TestStatusServesTheFormOptions(t *testing.T) {
	a := testapp.New(t)
	o := status(t, a).Options
	year := time.Now().In(people.Dhaka).Year()
	if len(o.Sessions) != 7 || o.Sessions[0].Year != year || o.Sessions[6].Year != year-6 ||
		o.Sessions[0].Label != fmt.Sprintf("%d-%02d", year, (year+1)%100) {
		t.Fatalf("sessions: %+v", o.Sessions)
	}
	// The 28 SUST departments, by school (or institute), with the usual short codes.
	bySchool := map[string][]string{}
	for _, d := range o.Departments {
		bySchool[d.School] = append(bySchool[d.School], d.Value)
	}
	for school, want := range map[string][]string{
		"Agriculture and Mineral Sciences":                      {"FES"},
		"Applied Sciences and Technology":                       {"ARC", "CEP", "CEE", "CSE", "EEE", "FET", "IPE", "MEE", "PME"},
		"Life Sciences":                                         {"BMB", "GEB"},
		"Management and Business Administration":                {"BBA"},
		"Physical Sciences":                                     {"CHE", "GEE", "MAT", "OCG", "PHY", "STA"},
		"Social Sciences":                                       {"ANP", "BNG", "ECO", "ENG", "PSS", "PAD", "SCW", "SOC"},
		"Institute of Information and Communication Technology": {"SWE"},
	} {
		if !slices.Equal(bySchool[school], want) {
			t.Errorf("%s: %v, want %v", school, bySchool[school], want)
		}
	}
	if len(o.Departments) != 28 || len(bySchool) != 7 {
		t.Fatalf("departments: %+v", o.Departments)
	}
	if !slices.ContainsFunc(o.Departments, func(d membership.DepartmentOption) bool {
		return d.Value == "CSE" && d.Label == "Computer Science and Engineering"
	}) {
		t.Fatalf("departments: %+v", o.Departments)
	}
	if len(o.Interests) < 5 || o.Interests[0].Value == "" || o.Interests[0].Label == "" {
		t.Fatalf("interests: %+v", o.Interests)
	}
	if !slices.Equal(o.BloodGroups, []people.BloodGroup{"A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"}) {
		t.Fatalf("blood groups: %+v", o.BloodGroups)
	}
}

// membership.review reaches a committee member through the position role mapping.
func TestReviewerRoleThroughAPosition(t *testing.T) {
	a := testapp.New(t)
	person := a.QueryString(t, `INSERT INTO persons (handle, name, email) VALUES ('rev', 'Rev', 'rev@example.com') RETURNING id`)
	term := a.QueryString(t, `INSERT INTO terms (slug, label, starts_on) VALUES ('2026-27', '2026–27', '2026-10-01') RETURNING id`)
	pos := a.QueryString(t, `SELECT id FROM positions ORDER BY rank LIMIT 1`)
	admin := a.As(a.Account(t, "admin@example.com"), "roles.manage")
	if r := admin.Do("PUT", "/api/v1/positions/"+pos+"/roles", map[string][]string{"roles": {"membership_reviewer"}}); r.Status() >= 300 {
		t.Fatalf("map role: %d %s", r.Status(), r.Body())
	}
	a.Exec(t, `INSERT INTO committee_seats (term_id, position_id, person_id) VALUES ($1, $2, $3)`, term, pos, person)
	if err := a.Svc.Access.SetCurrentTerm(t.Context(), term); err != nil {
		t.Fatal(err)
	}
	rev := a.AsUser(t, a.Account(t, "rev@example.com"))
	if r := rev.Do("GET", "/api/v1/membership/drives", nil); r.Status() != 200 {
		t.Fatalf("reviewer via position: %d %s", r.Status(), r.Body())
	}
}

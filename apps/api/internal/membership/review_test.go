package membership_test

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/membership"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/people"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/testapp"
)

// student is a valid application for a distinct student n.
func student(n int, changes map[string]any) map[string]any {
	in := with(map[string]any{
		"fullName":       "Student " + string(rune('A'+n)),
		"email":          "student" + string(rune('a'+n)) + "@example.com",
		"registrationNo": "2025331" + string(rune('0'+n)) + "00",
	})
	for k, v := range changes {
		in[k] = v
	}
	return in
}

func mustApply(t *testing.T, a *testapp.App, in map[string]any) {
	t.Helper()
	if st, code := apply(a, in); st != 201 {
		t.Fatalf("apply %v: %d %s", in["email"], st, code)
	}
}

func list(t *testing.T, a *testapp.App, query string) []membership.Application {
	t.Helper()
	r := a.As("reviewer", membership.Review).Do("GET", "/api/v1/membership/applications?"+query, nil)
	if r.Status() != 200 {
		t.Fatalf("list %s: %d %s", query, r.Status(), r.Body())
	}
	var out []membership.Application
	r.JSON(&out)
	return out
}

func emails(apps []membership.Application) []string {
	out := []string{}
	for _, x := range apps {
		out = append(out, x.Email)
	}
	return out
}

func TestReviewListShowsADrivesApplications(t *testing.T) {
	a := testapp.New(t)
	old := openDrive(t, a, "2025-26 intake")
	mustApply(t, a, student(0, nil))
	closeDrive(t, a, old)
	d := openDrive(t, a, "2026-27 intake")
	mustApply(t, a, student(1, map[string]any{"whatsapp": "01812 345678", "otherInterest": "Robotics"}))
	mustApply(t, a, student(2, nil))

	got := list(t, a, "drive="+d.ID)
	if len(got) != 2 || got[0].Email != "studentb@example.com" || got[1].Email != "studentc@example.com" {
		t.Fatalf("drive list: %v", emails(got))
	}
	x := got[0]
	if x.ID == "" || x.DriveID != d.ID || x.FullName != "Student B" || x.Phone == nil || *x.Phone != "+8801712345678" ||
		x.WhatsApp == nil || *x.WhatsApp != "01812345678" || x.RegistrationNo == nil || *x.RegistrationNo != "2025331100" ||
		x.Department != "CSE" || x.BloodGroup == nil || *x.BloodGroup != "O+" || len(x.Interests) != 2 || x.OtherInterest != "Robotics" ||
		len(x.Skills) != 2 || x.Comments != "Looking forward to it." || !x.OrganisingHelp ||
		x.Status != membership.Pending || x.RejectionReason != nil || x.DecidedAt != nil || x.CreatedAt.IsZero() {
		t.Fatalf("application fields: %+v", x)
	}
	if s := x.Session; x.SessionLabel != fmt.Sprintf("%d-%02d", s, (s+1)%100) {
		t.Errorf("session label %q for %d", x.SessionLabel, s)
	}
	if got := list(t, a, "drive="+old.ID); len(got) != 1 || got[0].Email != "studenta@example.com" {
		t.Fatalf("old drive: %v", emails(got))
	}
	if r := a.As("reviewer", membership.Review).Do("GET", "/api/v1/membership/applications", nil); r.Status() != 422 {
		t.Fatalf("no drive: %d %s", r.Status(), r.Body())
	}
}

func TestReviewNeedsThePermission(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	mustApply(t, a, student(0, nil))
	id := list(t, a, "drive="+d.ID)[0].ID
	committee := a.As(a.Account(t, "committee@example.com"), "people.manage", "events.manage")
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/v1/membership/applications?drive=" + d.ID},
		{"GET", "/api/v1/membership/applications/" + id},
		{"GET", "/api/v1/membership/applications.csv?drive=" + d.ID},
		{"POST", "/api/v1/membership/applications/" + id + "/reject"},
	} {
		if r := a.Anonymous().Do(c.method, c.path, map[string]string{}); r.Status() != 401 {
			t.Errorf("anonymous %s %s: %d", c.method, c.path, r.Status())
		}
		if r := committee.Do(c.method, c.path, map[string]string{}); r.Status() != 403 {
			t.Errorf("committee %s %s: %d", c.method, c.path, r.Status())
		}
	}
}

func detail(t *testing.T, a *testapp.App, id string) membership.Application {
	t.Helper()
	r := a.As("reviewer", membership.Review).Do("GET", "/api/v1/membership/applications/"+id, nil)
	if r.Status() != 200 {
		t.Fatalf("detail %s: %d %s", id, r.Status(), r.Body())
	}
	var x membership.Application
	r.JSON(&x)
	return x
}

func TestKnownEmailHint(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	a.Exec(t, `INSERT INTO persons (handle, name, email) VALUES ('rafi', 'Rafi Guest', 'studentb@example.com')`)
	a.Exec(t, `INSERT INTO persons (handle, name, email, member_since) VALUES ('mitu', 'Mitu Member', 'studentc@example.com', '2025-03-01')`)
	mustApply(t, a, student(0, nil))
	mustApply(t, a, student(1, nil))
	mustApply(t, a, student(2, map[string]any{"email": "StudentC@Example.com"}))

	got := list(t, a, "drive="+d.ID)
	if len(got) != 3 {
		t.Fatalf("list: %v", emails(got))
	}
	if got[0].KnownPerson != nil {
		t.Errorf("no match: %+v", got[0].KnownPerson)
	}
	if k := got[1].KnownPerson; k == nil || k.Handle != "rafi" || k.Name != "Rafi Guest" || k.Status != people.StatusGuest || k.MemberSince != nil {
		t.Errorf("guest: %+v", k)
	}
	if k := got[2].KnownPerson; k == nil || k.Handle != "mitu" || k.Status != people.StatusMember || k.MemberSince == nil || *k.MemberSince != "2025-03-01" {
		t.Errorf("member: %+v", k)
	}

	// The detail shows the same application and hint.
	x := detail(t, a, got[2].ID)
	if x.ID != got[2].ID || x.Email != "studentc@example.com" || x.Phone == nil || x.KnownPerson == nil || x.KnownPerson.Status != people.StatusMember {
		t.Errorf("detail: %+v", x)
	}
	if x := detail(t, a, got[0].ID); x.KnownPerson != nil {
		t.Errorf("detail without a match: %+v", x.KnownPerson)
	}
	for _, id := range []string{"not-an-id", "00000000-0000-0000-0000-000000000000"} {
		if r := a.As("reviewer", membership.Review).Do("GET", "/api/v1/membership/applications/"+id, nil); r.Status() != 404 {
			t.Errorf("unknown %s: %d", id, r.Status())
		}
	}
}

func TestCSVExport(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	depts := membership.Department("").Enum()
	mustApply(t, a, student(0, map[string]any{"department": depts[0], "fullName": "=HYPERLINK(1)", "organisingHelp": false}))
	mustApply(t, a, student(1, map[string]any{"department": depts[1], "whatsapp": "01812345678", "otherInterest": "Robotics",
		"interests": []string{"research", "open_source"}, "skills": []string{"Go", "SQL"}, "comments": "Hi, there", "organisingHelp": true}))

	r := a.As("reviewer", membership.Review).Do("GET", "/api/v1/membership/applications.csv?drive="+d.ID+"&department="+depts[1], nil)
	if r.Status() != 200 || !strings.HasPrefix(r.Header().Get("Content-Type"), "text/csv") ||
		!strings.Contains(r.Header().Get("Content-Disposition"), "attachment") || r.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("csv: %d %v", r.Status(), r.Header())
	}
	rows, err := csv.NewReader(bytes.NewReader(r.Body())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	header := "id,full_name,email,phone,whatsapp,registration_no,department,department_code,session,blood_group,interests," +
		"other_interest,skills,comments,organising_help,status,rejection_reason,decided_by,decided_at,person_id,applied_at"
	if len(rows) != 2 || strings.Join(rows[0], ",") != header {
		t.Fatalf("csv rows: %q", rows)
	}
	b := list(t, a, "drive="+d.ID+"&department="+depts[1])[0]
	session := time.Now().In(people.Dhaka).Year() - 1
	row := rows[1]
	want := []string{b.ID, "Student B", "studentb@example.com", "+8801712345678", "01812345678", "2025331100",
		"Architecture", depts[1], fmt.Sprintf("%d-%02d", session, (session+1)%100), "O+", "research; open_source", "Robotics",
		"Go; SQL", "Hi, there", "yes", "pending", "", "", "", ""}
	if !slices.Equal(row[:len(want)], want) {
		t.Errorf("row:\n got %q\nwant %q", row[:len(want)], want)
	}
	if _, err := time.Parse(time.RFC3339, row[20]); err != nil {
		t.Errorf("applied_at %q: %v", row[20], err)
	}

	// The whole drive, a decided one, and formula-looking names are defused.
	first := list(t, a, "drive="+d.ID)[0]
	if st, code, _ := approve(a, a.Account(t, "reviewer@example.com"), first.ID); st != 200 {
		t.Fatalf("approve: %d %s", st, code)
	}
	approved := detail(t, a, first.ID)
	r = a.As("reviewer", membership.Review).Do("GET", "/api/v1/membership/applications.csv?drive="+d.ID, nil)
	rows, _ = csv.NewReader(bytes.NewReader(r.Body())).ReadAll()
	if len(rows) != 3 || rows[1][1] != "'=HYPERLINK(1)" || rows[1][14] != "no" || rows[1][6] != "Forestry and Environmental Science" {
		t.Errorf("all rows: %q", rows)
	}
	if got := rows[1]; got[0] != first.ID || got[15] != "approved" || got[17] != "reviewer@example.com" ||
		got[18] != approved.DecidedAt.Format(time.RFC3339) || got[19] != *approved.PersonID {
		t.Errorf("decided row: %q", got)
	}
	if r := a.As("reviewer", membership.Review).Do("GET", "/api/v1/membership/applications.csv", nil); r.Status() != 422 {
		t.Errorf("no drive: %d", r.Status())
	}
}

func reject(a *testapp.App, as, id string, body any) (int, string, membership.Application) {
	r := a.As(as, membership.Review).Do("POST", "/api/v1/membership/applications/"+id+"/reject", body)
	var x membership.Application
	if r.Status() == 200 {
		r.JSON(&x)
	}
	return r.Status(), r.ErrorCode(), x
}

func TestRejectWithAReason(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	reviewer := a.Account(t, "Reviewer@example.com")
	mustApply(t, a, student(0, nil))
	id := list(t, a, "drive="+d.ID)[0].ID

	before := time.Now().Add(-time.Minute)
	st, code, x := reject(a, reviewer, id, map[string]any{"reason": "  Not a SUST student  "})
	if st != 200 || x.Status != membership.Rejected || x.RejectionReason == nil || *x.RejectionReason != "Not a SUST student" ||
		x.DecidedAt == nil || x.DecidedAt.Before(before) || x.DecidedBy == nil || *x.DecidedBy != "Reviewer@example.com" {
		t.Fatalf("reject: %d %s %+v", st, code, x)
	}
	if got := detail(t, a, id); got.Status != membership.Rejected || got.DecidedBy == nil {
		t.Errorf("detail after reject: %+v", got)
	}
	if got := names(list(t, a, "drive="+d.ID+"&status=rejected")); got != "studenta" {
		t.Errorf("rejected filter: %q", got)
	}

	sent := a.Mail.Sent()
	if len(sent) != 1 || len(sent[0].To) != 1 || sent[0].To[0] != "studenta@example.com" ||
		!strings.Contains(sent[0].Subject, "Binary SUST") || !strings.Contains(sent[0].Text, "Student A") ||
		!strings.Contains(sent[0].Text, "2026-27 intake") || !strings.Contains(sent[0].Text, "Reason: Not a SUST student") {
		t.Fatalf("rejection email: %+v", sent)
	}

	// Decisions are final.
	if st, code, _ := reject(a, reviewer, id, map[string]any{}); st != 409 || code != "already_decided" {
		t.Errorf("reject twice: %d %s", st, code)
	}
	if len(a.Mail.Sent()) != 1 {
		t.Errorf("a refused decision sent mail")
	}
	if st, _, _ := reject(a, reviewer, "00000000-0000-0000-0000-000000000000", map[string]any{}); st != 404 {
		t.Errorf("reject unknown: %d", st)
	}
	if st, _, _ := reject(a, reviewer, id, map[string]any{"reason": strings.Repeat("x", 501)}); st != 422 {
		t.Errorf("long reason: %d", st)
	}
}

func TestRejectWithoutAReason(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	mustApply(t, a, student(0, nil))
	mustApply(t, a, student(1, nil))
	got := list(t, a, "drive="+d.ID)
	reviewer := a.Account(t, "reviewer@example.com")

	// No reason at all, and a blank one, both send the generic email.
	for i, body := range []any{map[string]any{}, map[string]any{"reason": "   "}} {
		st, code, x := reject(a, reviewer, got[i].ID, body)
		if st != 200 || x.Status != membership.Rejected || x.RejectionReason != nil {
			t.Fatalf("reject %d: %d %s %+v", i, st, code, x)
		}
	}
	sent := a.Mail.Sent()
	if len(sent) != 2 || sent[0].To[0] != "studenta@example.com" || sent[1].To[0] != "studentb@example.com" {
		t.Fatalf("rejection emails: %+v", sent)
	}
	for _, m := range sent {
		if strings.Contains(m.Text, "Reason:") || !strings.Contains(m.Text, "not able to accept") {
			t.Errorf("generic rejection email: %q", m.Text)
		}
	}
}

func TestReapplyAfterRejection(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	mustApply(t, a, student(0, nil))
	id := list(t, a, "drive="+d.ID)[0].ID
	if st, code := apply(a, student(0, nil)); st != 409 || code != "already_applied" {
		t.Fatalf("duplicate while pending: %d %s", st, code)
	}
	if st, code, _ := reject(a, a.Account(t, "reviewer@example.com"), id, map[string]any{"reason": "Duplicate"}); st != 200 {
		t.Fatalf("reject: %d %s", st, code)
	}
	// The same email and registration number apply again in the same drive.
	mustApply(t, a, student(0, map[string]any{"fullName": "Student A Again"}))
	got := list(t, a, "drive="+d.ID)
	if len(got) != 2 || got[0].Status != membership.Rejected || got[1].Status != membership.Pending || got[1].FullName != "Student A Again" {
		t.Fatalf("after re-applying: %+v", got)
	}
}

// names lists the applicants' email local parts, space-separated.
func names(apps []membership.Application) string {
	out := []string{}
	for _, e := range emails(apps) {
		out = append(out, strings.TrimSuffix(e, "@example.com"))
	}
	return strings.Join(out, " ")
}

func TestReviewFilters(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	depts := membership.Department("").Enum()
	mustApply(t, a, student(0, map[string]any{"department": depts[0], "interests": []string{"research"}, "organisingHelp": false}))
	mustApply(t, a, student(1, map[string]any{"department": depts[1], "interests": []string{"research", "open_source"}, "organisingHelp": true}))
	mustApply(t, a, student(2, map[string]any{"department": depts[1], "interests": []string{"cybersecurity"}, "organisingHelp": false}))
	q := "drive=" + d.ID
	for query, want := range map[string]string{
		q:                             "studenta studentb studentc",
		q + "&status=pending":         "studenta studentb studentc",
		q + "&status=rejected":        "",
		q + "&department=" + depts[1]: "studentb studentc",
		q + "&interest=research":      "studenta studentb",
		q + "&organisingHelp=true":    "studentb",
		q + "&organisingHelp=false":   "studenta studentc",
		q + "&department=" + depts[1] + "&interest=research": "studentb",
	} {
		if got := names(list(t, a, query)); got != want {
			t.Errorf("%s: got %q, want %q", query, got, want)
		}
	}
	if r := a.As("reviewer", membership.Review).Do("GET", "/api/v1/membership/applications?"+q+"&status=maybe", nil); r.Status() != 422 {
		t.Errorf("unknown status: %d", r.Status())
	}
}

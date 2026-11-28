package membership_test

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/membership"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/people"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/testapp"
)

func approve(a *testapp.App, as, id string) (int, string, membership.Application) {
	r := a.As(as, membership.Review).Do("POST", "/api/v1/membership/applications/"+id+"/approve", nil)
	var x membership.Application
	if r.Status() == 200 {
		r.JSON(&x)
	}
	return r.Status(), r.ErrorCode(), x
}

// personByEmail reads a Person the way people managers do.
func personByEmail(t *testing.T, a *testapp.App, email string) (people.Person, int) {
	t.Helper()
	pm := a.As("pm", people.Manage)
	var rows []people.PersonRow
	pm.Do("GET", "/api/v1/people", nil).JSON(&rows)
	n := 0
	var id string
	for _, r := range rows {
		if r.Email != nil && *r.Email == email {
			n++
			id = r.ID
		}
	}
	var p people.Person
	if n > 0 {
		pm.Do("GET", "/api/v1/people/"+id, nil).JSON(&p)
	}
	return p, n
}

func today() string { return people.Today(time.Now()).Format(time.DateOnly) }

func TestApproveANewEmailMakesAnUnlistedMember(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	mustApply(t, a, with(map[string]any{"whatsapp": "01812 345678"}))
	id := list(t, a, "drive="+d.ID)[0].ID
	if _, err := a.SignIn("nusrat@example.com"); err == nil {
		t.Fatal("an Applicant must not sign in before approval")
	}

	reviewer := a.Account(t, "Reviewer@example.com")
	before := time.Now().Add(-time.Minute)
	st, code, x := approve(a, reviewer, id)
	if st != 200 || x.Status != membership.Approved || x.DecidedAt == nil || x.DecidedAt.Before(before) ||
		x.DecidedBy == nil || *x.DecidedBy != "Reviewer@example.com" || x.PersonID == nil || x.RejectionReason != nil {
		t.Fatalf("approve: %d %s %+v", st, code, x)
	}
	if x.KnownPerson == nil || x.KnownPerson.ID != *x.PersonID || x.KnownPerson.Status != people.StatusMember {
		t.Fatalf("hint after approval: %+v", x.KnownPerson)
	}

	p, n := personByEmail(t, a, "nusrat@example.com")
	if n != 1 || p.ID != *x.PersonID {
		t.Fatalf("one Person for the email, got %d", n)
	}
	if p.Listed || p.Status != people.StatusMember || p.Affiliation != people.Student || p.MemberSince == nil || *p.MemberSince != today() ||
		p.Name != "Nusrat Jahan" || p.Department != "CSE" || p.Batch == nil || *p.Batch != session || p.Handle != "nusrat-jahan" {
		t.Fatalf("new Person: %+v", p)
	}
	if p.Phone == nil || *p.Phone != "+8801712345678" || p.WhatsApp == nil || *p.WhatsApp != "01812345678" ||
		p.RegistrationNo == nil || *p.RegistrationNo != regNo(42) || p.BloodGroup == nil || *p.BloodGroup != "O+" {
		t.Fatalf("private fields: %+v", p)
	}
	var pf people.Portfolio
	acct, err := a.SignIn("Nusrat@Example.com")
	if err != nil {
		t.Fatalf("the new Member signs in through the real directory: %v", err)
	}
	if r := a.As(acct, people.EditOwn).Do("GET", "/api/v1/me/portfolio", nil); r.Status() != 200 {
		t.Fatalf("own portfolio: %d %s", r.Status(), r.Body())
	} else {
		r.JSON(&pf)
	}
	if strings.Join(pf.Skills, ",") != "C++,Python" {
		t.Errorf("skills: %v", pf.Skills)
	}

	// Unlisted: not on the public site until they opt in.
	pub, err := a.Svc.People.Published(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, pp := range pub.People {
		if pp.Handle == p.Handle {
			t.Fatal("a new Member must stay off the public site")
		}
	}

	sent := a.Mail.Sent()
	if len(sent) != 1 || sent[0].To[0] != "nusrat@example.com" || !strings.Contains(sent[0].Subject, "Binary SUST") ||
		!strings.Contains(sent[0].Text, "Nusrat Jahan") || !strings.Contains(sent[0].Text, "2026-27 intake") ||
		!strings.Contains(sent[0].Text, "http://site.test/login") {
		t.Fatalf("approval email: %+v", sent)
	}
}

func TestApproveAnExistingPersonUpdatesThemInstead(t *testing.T) {
	a := testapp.New(t)
	pm := a.As("pm", people.Manage)
	// A guest who came to an event, already listed, with an old membership start.
	r := pm.Do("POST", "/api/v1/people", map[string]any{"handle": "rafi", "name": "Rafi", "email": "nusrat@example.com",
		"affiliation": "guest", "listed": true, "memberSince": "2020-03-01", "department": "", "whatsapp": "01999 999999"})
	if r.Status() != 201 {
		t.Fatalf("guest: %d %s", r.Status(), r.Body())
	}
	var guest people.Person
	r.JSON(&guest)
	a.Exec(t, `UPDATE persons SET skills = '{python,Go}' WHERE id = $1`, guest.ID)

	d := openDrive(t, a, "2026-27 intake")
	mustApply(t, a, valid())
	id := list(t, a, "drive="+d.ID)[0].ID
	st, code, x := approve(a, "reviewer", id)
	if st != 200 || x.PersonID == nil || *x.PersonID != guest.ID {
		t.Fatalf("approve: %d %s %+v", st, code, x)
	}
	p, n := personByEmail(t, a, "nusrat@example.com")
	if n != 1 {
		t.Fatalf("approval must not duplicate the Person: %d", n)
	}
	if p.Handle != "rafi" || !p.Listed || p.Status != people.StatusMember || p.Affiliation != people.Student ||
		*p.MemberSince != "2020-03-01" || p.Name != "Nusrat Jahan" || p.Department != "CSE" || *p.Batch != session {
		t.Fatalf("updated Person: %+v", p)
	}
	if *p.Phone != "+8801712345678" || *p.RegistrationNo != regNo(42) || *p.BloodGroup != "O+" || *p.WhatsApp != "01999999999" {
		t.Fatalf("private fields (WhatsApp kept when the application has none): %+v", p)
	}
	if skills := a.QueryString(t, `SELECT array_to_string(skills, ',') FROM persons WHERE id = $1`, guest.ID); skills != "python,Go,C++" {
		t.Errorf("merged skills: %q", skills)
	}
}

func TestApproveSetsALaterMembershipStartToToday(t *testing.T) {
	a := testapp.New(t)
	a.Exec(t, `INSERT INTO persons (handle, name, email, member_since) VALUES ('later', 'Later', 'nusrat@example.com', '2999-01-01')`)
	d := openDrive(t, a, "2026-27 intake")
	mustApply(t, a, valid())
	if st, code, _ := approve(a, "reviewer", list(t, a, "drive="+d.ID)[0].ID); st != 200 {
		t.Fatalf("approve: %d %s", st, code)
	}
	if p, _ := personByEmail(t, a, "nusrat@example.com"); *p.MemberSince != today() || p.Status != people.StatusMember {
		t.Fatalf("membership start: %+v", p)
	}
}

func TestApproveAnAlumnusMakesThemAMemberAgain(t *testing.T) {
	a := testapp.New(t)
	a.Exec(t, `INSERT INTO persons (handle, name, email, member_since, graduated_on)
		VALUES ('old', 'Old', 'nusrat@example.com', '2018-01-01', '2022-06-30')`)
	if p, _ := personByEmail(t, a, "nusrat@example.com"); p.Status != people.StatusAlumni {
		t.Fatalf("setup: %+v", p)
	}
	d := openDrive(t, a, "2026-27 intake")
	mustApply(t, a, valid())
	if st, code, _ := approve(a, "reviewer", list(t, a, "drive="+d.ID)[0].ID); st != 200 {
		t.Fatalf("approve: %d %s", st, code)
	}
	// The application says they are a current student, so the graduation date goes.
	if p, _ := personByEmail(t, a, "nusrat@example.com"); p.GraduatedOn != nil || p.Status != people.StatusMember ||
		*p.MemberSince != "2018-01-01" {
		t.Fatalf("approved alumnus: %+v", p)
	}
}

func TestApprovalIsFinal(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	mustApply(t, a, student(0, nil))
	mustApply(t, a, student(1, nil))
	got := list(t, a, "drive="+d.ID)
	if st, code, _ := approve(a, "reviewer", got[0].ID); st != 200 {
		t.Fatalf("approve: %d %s", st, code)
	}
	if st, code, _ := approve(a, "reviewer", got[0].ID); st != 409 || code != "already_decided" {
		t.Errorf("approve twice: %d %s", st, code)
	}
	if st, code, _ := reject(a, "reviewer", got[0].ID, map[string]any{}); st != 409 || code != "already_decided" {
		t.Errorf("reject an approved one: %d %s", st, code)
	}
	if st, _, _ := reject(a, "reviewer", got[1].ID, map[string]any{}); st != 200 {
		t.Fatalf("reject: %d", st)
	}
	if st, code, _ := approve(a, "reviewer", got[1].ID); st != 409 || code != "already_decided" {
		t.Errorf("approve a rejected one: %d %s", st, code)
	}
	if st, _, _ := approve(a, "reviewer", "00000000-0000-0000-0000-000000000000"); st != 404 {
		t.Errorf("approve unknown: %d", st)
	}
	if st, _, _ := approve(a, "reviewer", "nope"); st != 404 {
		t.Errorf("approve invalid id: %d", st)
	}
	if _, n := personByEmail(t, a, "studentb@example.com"); n != 0 {
		t.Error("a rejected Applicant must not become a Person")
	}
	if sent := a.Mail.Sent(); len(sent) != 2 {
		t.Errorf("one approval and one rejection email, got %d", len(sent))
	}
}

func TestApproveNeedsThePermission(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	mustApply(t, a, student(0, nil))
	id := list(t, a, "drive="+d.ID)[0].ID
	committee := a.As(a.Account(t, "committee@example.com"), "people.manage", "events.manage")
	for _, c := range []struct {
		path string
		body any
	}{
		{"/api/v1/membership/applications/" + id + "/approve", nil},
		{"/api/v1/membership/applications/approve", map[string]any{"ids": []string{id}}},
	} {
		if r := a.Anonymous().Do("POST", c.path, c.body); r.Status() != 401 {
			t.Errorf("anonymous %s: %d", c.path, r.Status())
		}
		if r := committee.Do("POST", c.path, c.body); r.Status() != 403 {
			t.Errorf("committee %s: %d", c.path, r.Status())
		}
	}
	if x := detail(t, a, id); x.Status != membership.Pending {
		t.Fatalf("still pending: %s", x.Status)
	}
}

func TestBulkApproveReturnsAResultPerID(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	for n := range 4 {
		mustApply(t, a, student(n, nil))
	}
	got := list(t, a, "drive="+d.ID)
	if st, _, _ := reject(a, "reviewer", got[1].ID, map[string]any{}); st != 200 {
		t.Fatal("reject")
	}
	unknown := "00000000-0000-0000-0000-000000000000"
	ids := []string{got[0].ID, got[1].ID, unknown, got[2].ID, "nope", got[0].ID, got[3].ID}
	reviewer := a.Account(t, "reviewer@example.com")
	r := a.As(reviewer, membership.Review).Do("POST", "/api/v1/membership/applications/approve", map[string]any{"ids": ids})
	if r.Status() != 200 {
		t.Fatalf("bulk: %d %s", r.Status(), r.Body())
	}
	var res []membership.ApprovalResult
	r.JSON(&res)
	want := []membership.ApprovalOutcome{"approved", "already_decided", "not_found", "approved", "not_found", "already_decided", "approved"}
	if len(res) != len(want) {
		t.Fatalf("results: %+v", res)
	}
	for i, w := range want {
		if res[i].ID != ids[i] || res[i].Outcome != w || (w == "approved") != (res[i].Application != nil) {
			t.Errorf("result %d: %+v, want %s", i, res[i], w)
		}
	}
	if res[0].Application.Status != membership.Approved || res[0].Application.PersonID == nil {
		t.Errorf("approved application: %+v", res[0].Application)
	}
	if got := names(list(t, a, "drive="+d.ID+"&status=approved")); got != "studenta studentc studentd" {
		t.Errorf("approved: %q", got)
	}
	approvals := 0
	for _, m := range a.Mail.Sent() {
		if strings.Contains(m.Text, "has been approved") {
			approvals++
		}
	}
	if approvals != 3 {
		t.Errorf("one approval email per approved application, got %d", approvals)
	}
	for _, email := range []string{"studenta@example.com", "studentc@example.com", "studentd@example.com"} {
		if _, err := a.SignIn(email); err != nil {
			t.Errorf("%s signs in: %v", email, err)
		}
	}

	for _, body := range []any{map[string]any{"ids": []string{}}, map[string]any{}} {
		if r := a.As(reviewer, membership.Review).Do("POST", "/api/v1/membership/applications/approve", body); r.Status() != 422 {
			t.Errorf("empty bulk %v: %d", body, r.Status())
		}
	}
}

func TestBulkApproveRecordsAFailureAndCarriesOn(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	for n := range 3 {
		mustApply(t, a, student(n, nil))
	}
	// An unexpected database error for one Applicant only.
	a.Exec(t, `CREATE FUNCTION refuse_studentb() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN IF NEW.email = 'studentb@example.com' THEN RAISE EXCEPTION 'boom'; END IF; RETURN NEW; END $$`)
	a.Exec(t, `CREATE TRIGGER refuse_studentb BEFORE INSERT ON persons FOR EACH ROW EXECUTE FUNCTION refuse_studentb()`)
	got := list(t, a, "drive="+d.ID)
	ids := []string{got[0].ID, got[1].ID, got[2].ID}
	r := a.As("reviewer", membership.Review).Do("POST", "/api/v1/membership/applications/approve", map[string]any{"ids": ids})
	if r.Status() != 200 {
		t.Fatalf("bulk: %d %s", r.Status(), r.Body())
	}
	var res []membership.ApprovalResult
	r.JSON(&res)
	want := []membership.ApprovalOutcome{"approved", "failed", "approved"}
	if len(res) != len(want) {
		t.Fatalf("results: %+v", res)
	}
	for i, w := range want {
		if res[i].ID != ids[i] || res[i].Outcome != w || (w == "approved") != (res[i].Application != nil) {
			t.Errorf("result %d: %+v, want %s", i, res[i], w)
		}
	}
	if x := detail(t, a, got[1].ID); x.Status != membership.Pending || x.PersonID != nil {
		t.Errorf("the failed one stays pending: %+v", x)
	}
	if _, n := personByEmail(t, a, "studentb@example.com"); n != 0 {
		t.Error("a failed approval leaves no Person")
	}
}

// The same new email applied in several drives, approved at the same moment: one Person, and
// every approval succeeds.
func TestApprovingTheSameNewEmailAtOnceMakesOnePerson(t *testing.T) {
	a := testapp.New(t)
	const drives, students = 3, 4
	for range drives {
		d := openDrive(t, a, "intake")
		for n := range students {
			mustApply(t, a, student(n, nil))
		}
		closeDrive(t, a, d)
	}
	var ids []string
	var all []membership.Drive
	a.As("reviewer", membership.Review).Do("GET", "/api/v1/membership/drives", nil).JSON(&all)
	for _, d := range all {
		for _, x := range list(t, a, "drive="+d.ID) {
			ids = append(ids, x.ID)
		}
	}
	statuses := make([]int, len(ids))
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			statuses[i], _, _ = approve(a, "reviewer", id)
		}()
	}
	wg.Wait()
	for i, st := range statuses {
		if st != 200 {
			t.Errorf("approve %d: %d", i, st)
		}
	}
	for n := range students {
		email := "student" + string(rune('a'+n)) + "@example.com"
		if _, count := personByEmail(t, a, email); count != 1 {
			t.Errorf("%s: %d Persons", email, count)
		}
	}
}

func TestApprovedHandlesAreUnique(t *testing.T) {
	a := testapp.New(t)
	a.Exec(t, `INSERT INTO persons (handle, name) VALUES ('student-a', 'Someone Else')`)
	a.Exec(t, `INSERT INTO persons (handle, name) VALUES ('sb', 'Old')`)
	a.Exec(t, `INSERT INTO person_handles (handle, person_id) SELECT 'student-a-2', id FROM persons WHERE handle = 'sb'`)
	d := openDrive(t, a, "2026-27 intake")
	mustApply(t, a, student(0, nil))
	mustApply(t, a, student(1, map[string]any{"fullName": "নুসরাত"}))
	for _, x := range list(t, a, "drive="+d.ID) {
		if st, code, _ := approve(a, "reviewer", x.ID); st != 200 {
			t.Fatalf("approve %s: %d %s", x.Email, st, code)
		}
	}
	if p, _ := personByEmail(t, a, "studenta@example.com"); p.Handle != "student-a-3" {
		t.Errorf("taken and redirected handles are skipped: %q", p.Handle)
	}
	if p, _ := personByEmail(t, a, "studentb@example.com"); p.Handle != "studentb" {
		t.Errorf("a name with no Latin letters uses the email: %q", p.Handle)
	}
}

func TestBulkApproveTakesAtMost90(t *testing.T) {
	a := testapp.New(t)
	openDrive(t, a, "2026-27 intake")
	ids := make([]string, 91)
	for i := range ids {
		ids[i] = "00000000-0000-0000-0000-000000000000"
	}
	reviewer := a.Account(t, "reviewer@example.com")
	r := a.As(reviewer, membership.Review).Do("POST", "/api/v1/membership/applications/approve", map[string]any{"ids": ids})
	if r.Status() != 422 || !strings.Contains(string(r.Body()), "at most 90") {
		t.Fatalf("91 ids: %d %s", r.Status(), r.Body())
	}
	r = a.As(reviewer, membership.Review).Do("POST", "/api/v1/membership/applications/approve", map[string]any{"ids": ids[:90]})
	if r.Status() != 200 {
		t.Fatalf("90 ids: %d %s", r.Status(), r.Body())
	}
}

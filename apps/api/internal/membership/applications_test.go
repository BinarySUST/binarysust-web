package membership_test

import (
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/membership"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/people"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/testapp"
)

func openDrive(t *testing.T, a *testapp.App, label string) membership.Drive {
	t.Helper()
	r := a.As("reviewer", membership.Review).Do("POST", "/api/v1/membership/drives", map[string]string{"label": label})
	if r.Status() != 201 {
		t.Fatalf("open drive: %d %s", r.Status(), r.Body())
	}
	var d membership.Drive
	r.JSON(&d)
	return d
}

func closeDrive(t *testing.T, a *testapp.App, d membership.Drive) {
	t.Helper()
	if r := a.As("reviewer", membership.Review).Do("POST", "/api/v1/membership/drives/"+d.ID+"/close", nil); r.Status() != 200 {
		t.Fatalf("close drive: %d %s", r.Status(), r.Body())
	}
}

// session is the start year valid() applies with; its registration numbers start with it.
var session = time.Now().In(people.Dhaka).Year() - 1

// regNo is a 10-digit registration number in the session: YYYY + department code 331 + serial.
func regNo(serial int) string { return fmt.Sprintf("%d331%03d", session, serial) }

// valid is a complete application; tests change one field at a time.
func valid() map[string]any {
	return map[string]any{
		"fullName":       "Nusrat Jahan",
		"email":          "nusrat@example.com",
		"phone":          "+8801712345678",
		"registrationNo": regNo(42),
		"department":     "CSE",
		"session":        session,
		"bloodGroup":     "O+",
		"interests":      []string{"competitive_programming", "web_development"},
		"skills":         []string{"C++", "Python"},
		"comments":       "Looking forward to it.",
		"organisingHelp": true,
	}
}

func with(changes map[string]any) map[string]any {
	in := valid()
	for k, v := range changes {
		if v == nil {
			delete(in, k)
		} else {
			in[k] = v
		}
	}
	return in
}

func apply(a *testapp.App, in map[string]any) (int, string) {
	r := a.Anonymous().Do("POST", "/api/v1/membership/applications", in)
	return r.Status(), r.ErrorCode()
}

func TestApplicationValidation(t *testing.T) {
	a := testapp.New(t)
	openDrive(t, a, "2026-27 intake")
	year := time.Now().In(people.Dhaka).Year()
	for name, c := range map[string]struct {
		change map[string]any
		field  string
	}{
		"name required":           {map[string]any{"fullName": " "}, "fullName"},
		"email required":          {map[string]any{"email": nil}, "email"},
		"email invalid":           {map[string]any{"email": "not-an-email"}, "email"},
		"phone required":          {map[string]any{"phone": ""}, "phone"},
		"phone invalid":           {map[string]any{"phone": "call me"}, "phone"},
		"whatsapp invalid":        {map[string]any{"whatsapp": "nope"}, "whatsapp"},
		"registration required":   {map[string]any{"registrationNo": "  "}, "registrationNo"},
		"registration invalid":    {map[string]any{"registrationNo": "20#5"}, "registrationNo"},
		"registration letters":    {map[string]any{"registrationNo": fmt.Sprintf("%d331A42", session)}, "registrationNo"},
		"registration too short":  {map[string]any{"registrationNo": fmt.Sprintf("%d33142", session)}, "registrationNo"},
		"registration 11 digits":  {map[string]any{"registrationNo": fmt.Sprintf("%d3310042", session)}, "registrationNo"},
		"registration too long":   {map[string]any{"registrationNo": fmt.Sprintf("%d331000042", session)}, "registrationNo"},
		"registration other year": {map[string]any{"registrationNo": fmt.Sprintf("%d331042", session-1)}, "registrationNo"},
		"department required":     {map[string]any{"department": nil}, "department"},
		"department unknown":      {map[string]any{"department": "XYZ"}, "department"},
		"session required":        {map[string]any{"session": nil}, "session"},
		"session too new":         {map[string]any{"session": year + 1}, "session"},
		"session too old":         {map[string]any{"session": year - 7}, "session"},
		"blood group required":    {map[string]any{"bloodGroup": ""}, "bloodGroup"},
		"blood group unknown":     {map[string]any{"bloodGroup": "C+"}, "bloodGroup"},
		"interest unknown":        {map[string]any{"interests": []string{"knitting"}}, "interests"},
		"interest repeated":       {map[string]any{"interests": []string{"research", "research"}}, "interests"},
		"no interest at all":      {map[string]any{"interests": []string{}}, "interests"},
		"too many skills":         {map[string]any{"skills": make([]string, 31)}, "skills"},
		"comments too long":       {map[string]any{"comments": string(make([]byte, 2001))}, "comments"},
		"other interest too long": {map[string]any{"otherInterest": string(make([]byte, 201))}, "otherInterest"},
	} {
		r := a.Anonymous().Do("POST", "/api/v1/membership/applications", with(c.change))
		var body struct {
			Error struct {
				Fields map[string]string `json:"fields"`
			} `json:"error"`
		}
		r.JSON(&body)
		if r.Status() != 422 || body.Error.Fields[c.field] == "" {
			t.Errorf("%s: %d %s", name, r.Status(), r.Body())
		}
	}

	// WhatsApp is optional; "Other" alone counts as an interest; the oldest session is accepted.
	for name, change := range map[string]map[string]any{
		"no whatsapp":     {"whatsapp": nil},
		"blank whatsapp":  {"whatsapp": "", "email": "b@example.com", "registrationNo": regNo(2)},
		"only other":      {"interests": []string{}, "otherInterest": "Robotics", "email": "c@example.com", "registrationNo": regNo(3)},
		"oldest session":  {"session": year - 6, "email": "d@example.com", "registrationNo": fmt.Sprintf("%d331004", year-6)},
		"current session": {"session": year, "email": "e@example.com", "registrationNo": fmt.Sprintf("%d331005", year), "whatsapp": "01712 345678"},
		"12 digits":       {"email": "f@example.com", "registrationNo": fmt.Sprintf("%d33100006", session)},
	} {
		if st, code := apply(a, with(change)); st != 201 {
			t.Errorf("%s: %d %s", name, st, code)
		}
	}
}

// A SUST registration number starts with the session's start year, and the message says which year.
func TestRegistrationNoMatchesTheSession(t *testing.T) {
	a := testapp.New(t)
	openDrive(t, a, "2026-27 intake")
	r := a.Anonymous().Do("POST", "/api/v1/membership/applications",
		with(map[string]any{"registrationNo": fmt.Sprintf("%d331042", session+1)}))
	var body struct {
		Error struct {
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	r.JSON(&body)
	want := fmt.Sprintf("should start with your session year, %d", session)
	if r.Status() != 422 || body.Error.Fields["registrationNo"] != want {
		t.Fatalf("got %d %q, want %q", r.Status(), body.Error.Fields["registrationNo"], want)
	}
}

func TestDuplicateRule(t *testing.T) {
	a := testapp.New(t)
	d := openDrive(t, a, "2026-27 intake")
	if st, _ := apply(a, valid()); st != 201 {
		t.Fatalf("first: %d", st)
	}
	// The same email (in any case) or the same registration number (however it is written).
	for name, change := range map[string]map[string]any{
		"same email":        {"email": "Nusrat@Example.com", "registrationNo": regNo(111)},
		"same registration": {"email": "other@example.com", "registrationNo": fmt.Sprintf("%d-331 042", session)},
	} {
		if st, code := apply(a, with(change)); st != 409 || code != "already_applied" {
			t.Errorf("%s while pending: %d %s", name, st, code)
		}
	}

	setStatus := func(email, status string) {
		t.Helper()
		a.Exec(t, `UPDATE membership_applications SET status = $2, decided_at = now() WHERE email = $1 AND status = 'pending'`, email, status)
	}
	setStatus("nusrat@example.com", "approved")
	if st, code := apply(a, valid()); st != 409 || code != "already_applied" {
		t.Errorf("while approved: %d %s", st, code)
	}

	// A rejected application doesn't count: the real student can apply after a prank is rejected.
	a.Exec(t, `UPDATE membership_applications SET status = 'rejected' WHERE email = 'nusrat@example.com'`)
	if st, code := apply(a, valid()); st != 201 {
		t.Errorf("after rejection: %d %s", st, code)
	}

	// The same student can apply again in a later drive.
	setStatus("nusrat@example.com", "approved")
	closeDrive(t, a, d)
	openDrive(t, a, "2027-28 intake")
	if st, code := apply(a, valid()); st != 201 {
		t.Errorf("later drive: %d %s", st, code)
	}
}

// The duplicate response must not reveal whether the email belongs to a Person.
func TestDuplicateResponseHidesPersons(t *testing.T) {
	a := testapp.New(t)
	openDrive(t, a, "2026-27 intake")
	a.Exec(t, `INSERT INTO persons (handle, name, email) VALUES ('known', 'Known', 'known@example.com')`)
	send := func(email, no string) (int, string) {
		r := a.Anonymous().Do("POST", "/api/v1/membership/applications", with(map[string]any{"email": email, "registrationNo": no}))
		return r.Status(), string(r.Body())
	}
	strip := func(body string) string { // the request id differs per request
		return regexp.MustCompile(`"requestId":"[^"]*"`).ReplaceAllString(body, "")
	}
	for no, email := range map[string]string{regNo(1): "known@example.com", regNo(2): "stranger@example.com"} {
		if st, _ := send(email, no); st != 201 {
			t.Fatalf("first %s: %d", email, st)
		}
	}
	stKnown, known := send("known@example.com", regNo(901))
	stStranger, stranger := send("stranger@example.com", regNo(902))
	if stKnown != 409 || stKnown != stStranger || strip(known) != strip(stranger) {
		t.Fatalf("responses differ:\n%d %s\n%d %s", stKnown, known, stStranger, stranger)
	}
}

func TestSubmitWhileOpen(t *testing.T) {
	a := testapp.New(t)
	if st, code := apply(a, valid()); st != 409 || code != "drive_closed" {
		t.Fatalf("no drive: %d %s", st, code)
	}
	d := openDrive(t, a, "2026-27 intake")
	r := a.Anonymous().Do("POST", "/api/v1/membership/applications", valid())
	var rec membership.Receipt
	r.JSON(&rec)
	if r.Status() != 201 || rec.DriveLabel != "2026-27 intake" {
		t.Fatalf("submit: %d %s", r.Status(), r.Body())
	}
	closeDrive(t, a, d)
	if st, code := apply(a, with(map[string]any{"email": "late@example.com", "registrationNo": regNo(99)})); st != 409 || code != "drive_closed" {
		t.Fatalf("after close: %d %s", st, code)
	}
}

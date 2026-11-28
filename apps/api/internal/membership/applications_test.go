package membership_test

import (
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

// valid is a complete application; tests change one field at a time.
func valid() map[string]any {
	return map[string]any{
		"fullName":       "Nusrat Jahan",
		"email":          "nusrat@example.com",
		"phone":          "+8801712345678",
		"registrationNo": "2025331042",
		"department":     "CSE",
		"session":        time.Now().In(people.Dhaka).Year() - 1,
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
		"blank whatsapp":  {"whatsapp": "", "email": "b@example.com", "registrationNo": "2"},
		"only other":      {"interests": []string{}, "otherInterest": "Robotics", "email": "c@example.com", "registrationNo": "3"},
		"oldest session":  {"session": year - 6, "email": "d@example.com", "registrationNo": "4"},
		"current session": {"session": year, "email": "e@example.com", "registrationNo": "5", "whatsapp": "01712 345678"},
	} {
		if st, code := apply(a, with(change)); st != 201 {
			t.Errorf("%s: %d %s", name, st, code)
		}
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
	if st, code := apply(a, with(map[string]any{"email": "late@example.com", "registrationNo": "2025331099"})); st != 409 || code != "drive_closed" {
		t.Fatalf("after close: %d %s", st, code)
	}
}

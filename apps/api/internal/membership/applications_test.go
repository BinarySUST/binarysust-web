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

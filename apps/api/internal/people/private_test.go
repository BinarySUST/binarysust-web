package people_test

import (
	"strings"
	"testing"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/people"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/testapp"
)

// privateValues are the private contact details used below; none may ever leave the dashboard.
var privateValues = []string{"+8801712345678", "01812345678", "2021331042"}

func withPrivate(changes map[string]any) map[string]any {
	in := map[string]any{
		"handle": "nusrat", "name": "Nusrat Jahan", "email": "nusrat@example.com", "listed": true,
		"memberSince": "2022-01-10", "batch": 2021, "department": "CSE",
		"phone": "+880 1712-345678", "whatsapp": "01812 345678", "registrationNo": "2021-331 042", "bloodGroup": "AB-",
	}
	for k, v := range changes {
		in[k] = v
	}
	return in
}

func TestPeopleManagersEditPrivateContactFields(t *testing.T) {
	a := testapp.New(t)
	pm := a.As("pm", people.Manage)
	r := pm.Do("POST", "/api/v1/people", withPrivate(nil))
	if r.Status() != 201 {
		t.Fatalf("create: %d %s", r.Status(), r.Body())
	}
	var p people.Person
	r.JSON(&p)
	if p.Phone == nil || *p.Phone != "+8801712345678" || p.WhatsApp == nil || *p.WhatsApp != "01812345678" ||
		p.RegistrationNo == nil || *p.RegistrationNo != "2021331042" || p.BloodGroup == nil || *p.BloodGroup != "AB-" {
		t.Fatalf("private fields not normalised and stored: %+v", p)
	}

	var got people.Person
	pm.Do("GET", "/api/v1/people/"+p.ID, nil).JSON(&got)
	if got.RegistrationNo == nil || *got.RegistrationNo != "2021331042" || *got.BloodGroup != "AB-" {
		t.Fatalf("read back: %+v", got)
	}

	// Blank clears; the fields are optional.
	r = pm.Do("PUT", "/api/v1/people/"+p.ID, withPrivate(map[string]any{"phone": " ", "whatsapp": nil, "registrationNo": "", "bloodGroup": nil}))
	if r.Status() != 200 {
		t.Fatalf("clear: %d %s", r.Status(), r.Body())
	}
	r.JSON(&got)
	if got.Phone != nil || got.WhatsApp != nil || got.RegistrationNo != nil || got.BloodGroup != nil {
		t.Fatalf("cleared: %+v", got)
	}

	for field, bad := range map[string]any{"bloodGroup": "C+", "phone": "call me", "whatsapp": "12", "registrationNo": "abc"} {
		r := pm.Do("PUT", "/api/v1/people/"+p.ID, withPrivate(map[string]any{field: bad}))
		if r.Status() != 422 || !strings.Contains(string(r.Body()), field) {
			t.Errorf("%s %v: %d %s", field, bad, r.Status(), r.Body())
		}
	}
}

func TestPrivateContactFieldsAreNeverPublished(t *testing.T) {
	a := testapp.New(t)
	pm := a.As("pm", people.Manage)
	if r := pm.Do("POST", "/api/v1/people", withPrivate(nil)); r.Status() != 201 {
		t.Fatalf("create: %d %s", r.Status(), r.Body())
	}
	member := a.Account(t, "nusrat@example.com")
	if r := a.As("x", people.Manage).Do("GET", "/api/v1/people", nil); r.Status() != 200 {
		t.Fatalf("list: %d", r.Status())
	}

	// The published snapshot, as the site build and the dashboard preview read it.
	preview := a.As(member, people.EditOwn).Do("GET", "/api/v1/site/preview", nil)
	if preview.Status() != 200 || !strings.Contains(string(preview.Body()), `"handle":"nusrat"`) {
		t.Fatalf("preview: %d %s", preview.Status(), preview.Body())
	}
	// People responses for callers who cannot edit people.
	lookup := a.As(member, people.EditOwn).Do("GET", "/api/v1/people/lookup?q=nusrat", nil)
	if lookup.Status() != 200 || !strings.Contains(string(lookup.Body()), "nusrat") {
		t.Fatalf("lookup: %d %s", lookup.Status(), lookup.Body())
	}
	portfolio := a.As(member, people.EditOwn).Do("GET", "/api/v1/me/portfolio", nil)
	if portfolio.Status() != 200 {
		t.Fatalf("portfolio: %d %s", portfolio.Status(), portfolio.Body())
	}
	for name, body := range map[string]string{"snapshot": string(preview.Body()), "lookup": string(lookup.Body()), "portfolio": string(portfolio.Body())} {
		for _, v := range privateValues {
			if strings.Contains(body, v) {
				t.Errorf("%s leaks %q", name, v)
			}
		}
		for _, k := range []string{`"phone"`, `"whatsapp"`, `"registrationNo"`, `"bloodGroup"`} {
			if strings.Contains(body, k) {
				t.Errorf("%s has %s", name, k)
			}
		}
	}
	if r := a.As(member, people.EditOwn).Do("GET", "/api/v1/people", nil); r.Status() != 403 {
		t.Fatalf("non-managers must not read people: %d", r.Status())
	}
}

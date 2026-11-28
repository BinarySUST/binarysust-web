package people

import (
	"regexp"
	"strings"

	"github.com/sakib412/ekman"
)

// Private contact details (phone, WhatsApp, registration number, blood group) are kept like
// email: people managers see and edit them in the dashboard, and no public query selects them.

// BloodGroup is one of the eight ABO/Rh groups.
type BloodGroup string

// Enum lists the values.
func (BloodGroup) Enum() []string { return []string{"A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"} }

// Phone number limits: an optional leading + and 7 to 15 digits.
const (
	minPhoneDigits = 7
	maxPhoneDigits = 15
)

// NormalisePhone drops spaces, dashes, dots and parentheses. ok reports a plausible number:
// an optional leading + and 7 to 15 digits.
func NormalisePhone(s string) (string, bool) {
	p := strings.NewReplacer(" ", "", "-", "", ".", "", "(", "", ")", "").Replace(strings.TrimSpace(s))
	digits := strings.TrimPrefix(p, "+")
	if len(digits) < minPhoneDigits || len(digits) > maxPhoneDigits {
		return p, false
	}
	for _, c := range digits {
		if c < '0' || c > '9' {
			return p, false
		}
	}
	return p, true
}

// NormaliseRegistrationNo drops spaces and dashes and upper-cases letters, so "2025-331 042"
// and "2025331042" are the same student.
func NormaliseRegistrationNo(s string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "\t", "").Replace(strings.TrimSpace(s)))
}

// A Person's registration number is checked loosely (older students' numbers vary): 6 to 20
// digits and capitals once normalised. Applications check the current SUST format.
var personRegNoRE = regexp.MustCompile(`^[0-9A-Z]{6,20}$`)

// privateIn normalises the private fields in place; blank means none.
func privateIn(v *ekman.Validation, phone, whatsapp, regNo **string, blood **BloodGroup) {
	for field, p := range map[string]**string{"phone": phone, "whatsapp": whatsapp} {
		if *p == nil {
			continue
		}
		n, ok := NormalisePhone(**p)
		if n == "" {
			*p = nil
			continue
		}
		v.Check(ok, field, "enter a phone number with 7 to 15 digits")
		*p = &n
	}
	if *regNo != nil {
		n := NormaliseRegistrationNo(**regNo)
		if n == "" {
			*regNo = nil
		} else {
			v.Check(personRegNoRE.MatchString(n), "registrationNo", "use the digits of the SUST registration number")
			*regNo = &n
		}
	}
	if *blood != nil {
		if **blood == "" {
			*blood = nil
		} else {
			v.OneOf("bloodGroup", string(**blood), BloodGroup("").Enum()...)
		}
	}
}

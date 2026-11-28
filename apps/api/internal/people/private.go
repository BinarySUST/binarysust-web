package people

import (
	"regexp"
	"strings"

	"github.com/sakib412/ekman"
)

// Private contact details (phone, WhatsApp, registration number, blood group) are kept like
// email: people managers see and edit them in the dashboard, and no public query selects them.

// PrivateContact is the private contact details, kept together wherever they travel: a Person,
// the people editor's input, an Enrolment and a Membership Application. Null means none.
type PrivateContact struct {
	Phone          *string     `json:"phone"`
	WhatsApp       *string     `json:"whatsapp"`
	RegistrationNo *string     `json:"registrationNo"` // normalised: no spaces or dashes, letters upper-cased
	BloodGroup     *BloodGroup `json:"bloodGroup"`
}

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

// Normalise cleans the details in place, so blank means none (nil), and records malformed
// phone numbers and blood groups in v. It checks only the phone formats and the blood group;
// the registration number's rules differ (a Person's are loose, see normaliseLoose; an
// application checks the current SUST format), so callers check it.
func (c *PrivateContact) Normalise(v *ekman.Validation) {
	for field, p := range map[string]**string{"phone": &c.Phone, "whatsapp": &c.WhatsApp} {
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
	if c.RegistrationNo != nil {
		n := NormaliseRegistrationNo(*c.RegistrationNo)
		c.RegistrationNo = &n
		if n == "" {
			c.RegistrationNo = nil
		}
	}
	if c.BloodGroup != nil {
		if *c.BloodGroup == "" {
			c.BloodGroup = nil
		} else {
			v.OneOf("bloodGroup", string(*c.BloodGroup), BloodGroup("").Enum()...)
		}
	}
}

// normaliseLoose is Normalise with a Person's loose registration number check.
func (c *PrivateContact) normaliseLoose(v *ekman.Validation) {
	c.Normalise(v)
	if c.RegistrationNo != nil {
		v.Check(personRegNoRE.MatchString(*c.RegistrationNo), "registrationNo", "use the digits of the SUST registration number")
	}
}

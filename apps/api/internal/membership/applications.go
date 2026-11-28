package membership

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sakib412/ekman"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/pg"
)

// ApplicationIn is what an Applicant sends from the public /join form.
type ApplicationIn struct {
	FullName       string     `json:"fullName"`
	Email          string     `json:"email"`
	Phone          string     `json:"phone"`
	WhatsApp       *string    `json:"whatsapp,omitempty"`
	RegistrationNo string     `json:"registrationNo"`
	Department     Department `json:"department"`
	Session        int        `json:"session"` // start year: 2026 is "2026-27"
	BloodGroup     BloodGroup `json:"bloodGroup"`
	Interests      []Interest `json:"interests"`
	OtherInterest  string     `json:"otherInterest,omitempty"`
	Skills         []string   `json:"skills,omitempty"`
	Comments       string     `json:"comments,omitempty"`
	OrganisingHelp bool       `json:"organisingHelp"` // wants to help organise on-site programs
}

// Receipt confirms an accepted application. It says nothing about whether the email belongs
// to a Person.
type Receipt struct {
	DriveLabel string `json:"driveLabel"`
}

// Validation limits. The /join form checks the same rules on the client
// (apps/web/src/features/membership/rules.ts); the server is authoritative.
const (
	maxName          = 120
	maxEmail         = 254
	maxOtherInterest = 200
	maxSkills        = 30
	maxSkill         = 40
	maxComments      = 2000
	minPhoneDigits   = 7
	maxPhoneDigits   = 15
)

// normalise cleans the input in place and records every problem in v. The session range
// depends on the date, so this runs in the handler instead of as an ekman.Validator.
func (in *ApplicationIn) normalise(v *ekman.Validation, now time.Time) {
	in.FullName = strings.Join(strings.Fields(in.FullName), " ")
	v.Required("fullName", in.FullName)
	v.MaxLen("fullName", in.FullName, maxName)

	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	v.Required("email", in.Email)
	v.MaxLen("email", in.Email, maxEmail)
	v.Email("email", in.Email)

	var ok bool
	in.Phone, ok = normalisePhone(in.Phone)
	v.Required("phone", in.Phone)
	v.Check(in.Phone == "" || ok, "phone", "enter a phone number with 7 to 15 digits")
	if in.WhatsApp != nil {
		w, ok := normalisePhone(*in.WhatsApp)
		v.Check(w == "" || ok, "whatsapp", "enter a phone number with 7 to 15 digits")
		in.WhatsApp = &w
		if w == "" {
			in.WhatsApp = nil
		}
	}

	in.RegistrationNo = NormaliseRegistrationNo(in.RegistrationNo)
	v.Required("registrationNo", in.RegistrationNo)
	sessionValid := sessionOK(in.Session, now)
	if msg := registrationNoProblem(in.RegistrationNo, in.Session, sessionValid); msg != "" {
		v.Check(false, "registrationNo", msg)
	}

	v.Required("department", string(in.Department))
	v.OneOf("department", string(in.Department), Department("").Enum()...)
	v.Check(sessionValid, "session", "pick a session from the list")
	v.Required("bloodGroup", string(in.BloodGroup))
	v.OneOf("bloodGroup", string(in.BloodGroup), BloodGroup("").Enum()...)

	in.OtherInterest = strings.TrimSpace(in.OtherInterest)
	v.MaxLen("otherInterest", in.OtherInterest, maxOtherInterest)
	allowed := Interest("").Enum()
	seen := map[Interest]bool{}
	for _, i := range in.Interests {
		v.Check(slices.Contains(allowed, string(i)), "interests", "pick interests from the list")
		v.Check(!seen[i], "interests", "each interest only once")
		seen[i] = true
	}
	v.Check(len(in.Interests) > 0 || in.OtherInterest != "", "interests", "pick at least one interest, or describe one under Other")
	if in.Interests == nil {
		in.Interests = []Interest{}
	}

	v.Check(len(in.Skills) <= maxSkills, "skills", fmt.Sprintf("at most %d skills", maxSkills))
	skills := []string{}
	for _, sk := range in.Skills {
		sk = strings.Join(strings.Fields(sk), " ")
		if sk == "" || slices.ContainsFunc(skills, func(x string) bool { return strings.EqualFold(x, sk) }) {
			continue
		}
		v.MaxLen("skills", sk, maxSkill)
		skills = append(skills, sk)
	}
	in.Skills = skills

	in.Comments = strings.TrimSpace(in.Comments)
	v.MaxLen("comments", in.Comments, maxComments)
}

// A SUST registration number is the session's start year, a 3-digit department code and a
// serial: 2018136081 is session 2018-19, department 136. It has 10 or 12 digits. The department
// code is not checked (there is no full code map), and SUST's lookup endpoints are never called.
var regNoRE = regexp.MustCompile(`^(\d{10}|\d{12})$`)

// registrationNoProblem explains what is wrong with a normalised registration number, or
// returns "". The year prefix is only checked against a session from the list.
func registrationNoProblem(regNo string, session int, sessionValid bool) string {
	switch {
	case regNo == "":
		return "" // Required reports it
	case !regNoRE.MatchString(regNo):
		return "use the 10 or 12 digits of your SUST registration number"
	case sessionValid && regNo[:4] != strconv.Itoa(session):
		return fmt.Sprintf("should start with your session year, %d", session)
	}
	return ""
}

// NormaliseRegistrationNo drops spaces and dashes and upper-cases letters, so "2025-331 042"
// and "2025331042" are the same student.
func NormaliseRegistrationNo(s string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "\t", "").Replace(strings.TrimSpace(s)))
}

// normalisePhone drops spaces, dashes, dots and parentheses. ok reports a plausible number:
// an optional leading + and 7 to 15 digits.
func normalisePhone(s string) (string, bool) {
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

func (s *Service) apply(ctx context.Context, _ ekman.Caller, in *ApplicationIn) (Receipt, error) {
	var v ekman.Validation
	in.normalise(&v, s.now())
	if err := v.Err(); err != nil {
		return Receipt{}, err
	}
	var label string
	err := s.db.Q(ctx).QueryRowContext(ctx, `
		WITH d AS (SELECT id, label FROM membership_drives WHERE closed_at IS NULL)
		INSERT INTO membership_applications (drive_id, full_name, email, phone, whatsapp, registration_no, department,
		       session_year, blood_group, interests, other_interest, skills, comments, organising_help)
		SELECT d.id, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13 FROM d
		RETURNING (SELECT label FROM d)`,
		in.FullName, in.Email, in.Phone, in.WhatsApp, in.RegistrationNo, in.Department, in.Session, in.BloodGroup,
		textArray(in.Interests), in.OtherInterest, textArray(in.Skills), in.Comments, in.OrganisingHelp).Scan(&label)
	if errors.Is(err, sql.ErrNoRows) {
		return Receipt{}, ekman.Conflict("drive_closed", "membership applications are closed right now")
	}
	if pg.Unique(err) {
		// One message for both indexes, and never a word about existing Persons.
		return Receipt{}, ekman.Conflict("already_applied",
			"you have already applied in this Membership Drive with this email or registration number")
	}
	if err != nil {
		return Receipt{}, err
	}
	return Receipt{DriveLabel: label}, nil
}

// textArray is a Postgres text[] literal parameter for a list of strings.
func textArray[T ~string](xs []T) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = string(x)
	}
	return out
}

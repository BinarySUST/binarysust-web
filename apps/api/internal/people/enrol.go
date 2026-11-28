package people

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/pg"
)

// Enrolment is what makes a student a Member: an approved Membership Application.
type Enrolment struct {
	Email          string // lowercase
	Name           string
	Department     string
	Batch          int // session start year
	Skills         []string
	PrivateContact // copied to the Person; a nil one keeps theirs
}

// Enrol makes the Person with e's email a Member, creating them if needed, and returns their id.
// It runs in the caller's transaction (db.Tx), so a failure leaves no half-made Person.
//
//   - A new Person gets a generated unique handle and is unlisted: hidden from the public site
//     until they sign in and opt in.
//   - Membership starts today, unless it already started earlier (it is never moved).
//   - Name, department and batch are taken from e; skills are merged; the private contact
//     fields are copied when given. The affiliation becomes student, and a graduation date
//     is cleared: the application says they are a current student.
func (s *Service) Enrol(ctx context.Context, e Enrolment) (string, error) {
	today := Today(s.now())
	// Two approvals at once can race to create the same email (or handle): the insert that loses
	// does nothing, and the next round finds the winner's Person, or picks another handle.
	for range maxEnrolRounds {
		var id string
		var skills []string
		err := s.db.Q(ctx).QueryRowContext(ctx, `SELECT id, skills FROM persons WHERE email = $1 FOR UPDATE`, e.Email).
			Scan(&id, pg.Array(&skills))
		switch {
		case errors.Is(err, sql.ErrNoRows):
			id, err = s.createMember(ctx, e, today)
			if err == nil && id == "" {
				continue
			}
		case err == nil:
			_, err = s.db.Q(ctx).ExecContext(ctx, `
				UPDATE persons SET name = $2, department = $3, batch = $4, skills = $5, affiliation = 'student', graduated_on = NULL,
				       member_since = CASE WHEN member_since IS NULL OR member_since > $6 THEN $6 ELSE member_since END,
				       phone = coalesce($7, phone), whatsapp = coalesce($8, whatsapp), registration_no = coalesce($9, registration_no),
				       blood_group = coalesce($10, blood_group), updated_at = now()
				 WHERE id = $1`,
				id, e.Name, e.Department, e.Batch, mergeSkills(skills, e.Skills), today, e.Phone, e.WhatsApp,
				e.RegistrationNo, e.BloodGroup)
		}
		if err != nil {
			return "", err
		}
		return id, s.acc.LinkPersons(ctx)
	}
	return "", fmt.Errorf("people: enrol %s: still conflicting after %d rounds", e.Email, maxEnrolRounds)
}

// maxEnrolRounds bounds Enrol's retries after losing a race to create a Person.
const maxEnrolRounds = 5

// createMember inserts a new unlisted Member. It returns "" when another transaction took the
// email or the handle first (the insert waits for that one to commit).
func (s *Service) createMember(ctx context.Context, e Enrolment, today time.Time) (string, error) {
	handle, err := s.freeHandle(ctx, e.Name, e.Email)
	if err != nil {
		return "", err
	}
	var id string
	err = s.db.Q(ctx).QueryRowContext(ctx, `
		INSERT INTO persons (handle, name, email, affiliation, listed, department, batch, member_since, skills,
		                     phone, whatsapp, registration_no, blood_group)
		VALUES ($1, $2, $3, 'student', false, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT DO NOTHING RETURNING id`,
		handle, e.Name, e.Email, e.Department, e.Batch, today, mergeSkills(nil, e.Skills), e.Phone, e.WhatsApp,
		e.RegistrationNo, e.BloodGroup).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// freeHandle makes a handle from the name (or the email's local part, for names with no Latin
// letters) that no Person has and no old handle redirects from: "nusrat-jahan", then
// "nusrat-jahan-2", and so on.
func (s *Service) freeHandle(ctx context.Context, name, email string) (string, error) {
	base := slug(name)
	if len(base) < 2 {
		base = slug(strings.SplitN(email, "@", 2)[0])
	}
	if len(base) < 2 {
		base = "member"
	}
	for n := 1; ; n++ {
		h := base
		if n > 1 {
			suffix := fmt.Sprintf("-%d", n)
			h = strings.TrimRight(base[:min(len(base), 40-len(suffix))], "-") + suffix
		}
		var taken bool
		err := s.db.Q(ctx).QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM persons WHERE handle = $1) OR EXISTS (SELECT 1 FROM person_handles WHERE handle = $1)`,
			h).Scan(&taken)
		if err != nil || !taken {
			return h, err
		}
	}
}

// slug keeps ASCII letters and digits, lowercased, joined by single dashes, at most 40 long.
func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		default:
			dash = true
		}
	}
	out := b.String()
	if len(out) > 40 {
		out = strings.TrimRight(out[:40], "-")
	}
	return out
}

// mergeSkills appends the new skills the Person does not have yet (case-insensitively).
func mergeSkills(have, add []string) []string {
	out := append([]string{}, have...)
	for _, sk := range add {
		dup := false
		for _, h := range out {
			if strings.EqualFold(h, sk) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, sk)
		}
	}
	return out
}

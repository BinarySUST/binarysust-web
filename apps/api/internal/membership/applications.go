package membership

import (
	"context"
	"database/sql"
	"errors"

	"github.com/sakib412/ekman"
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

func (s *Service) apply(ctx context.Context, _ ekman.Caller, in *ApplicationIn) (Receipt, error) {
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

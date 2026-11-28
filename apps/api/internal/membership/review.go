package membership

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/sakib412/ekman"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/people"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/pg"
)

// ApplicationStatus is where a Membership Application stands. Decisions are final.
type ApplicationStatus string

// Application statuses.
const (
	Pending  ApplicationStatus = "pending"
	Approved ApplicationStatus = "approved"
	Rejected ApplicationStatus = "rejected"
)

// Enum lists the values.
func (ApplicationStatus) Enum() []string { return []string{"pending", "approved", "rejected"} }

// Application is a Membership Application as a reviewer sees it.
type Application struct {
	ID                    string            `json:"id"`
	DriveID               string            `json:"driveId"`
	FullName              string            `json:"fullName"`
	Email                 string            `json:"email"`
	people.PrivateContact                   // phone, registration number and blood group are always set
	Department            Department        `json:"department"`
	Session               int               `json:"session"`      // start year: 2026 is "2026-27"
	SessionLabel          string            `json:"sessionLabel"` // "2026-27"
	Interests             []Interest        `json:"interests"`
	OtherInterest         string            `json:"otherInterest"`
	Skills                []string          `json:"skills"`
	Comments              string            `json:"comments"`
	OrganisingHelp        bool              `json:"organisingHelp"`
	Status                ApplicationStatus `json:"status"`
	RejectionReason       *string           `json:"rejectionReason"`
	DecidedAt             *time.Time        `json:"decidedAt"`
	DecidedBy             *string           `json:"decidedBy"` // the deciding account's name, or its email
	PersonID              *string           `json:"personId"`  // the Person an approval made or updated
	CreatedAt             time.Time         `json:"createdAt"`
	// KnownPerson is the existing Person with this email, or null: approval updates that Person
	// instead of creating one. Computed when read; reviewers only.
	KnownPerson *KnownPerson `json:"knownPerson"`
}

// KnownPerson is the known-email hint: who the application's email already belongs to.
type KnownPerson struct {
	ID          string        `json:"id"`
	Handle      string        `json:"handle"`
	Name        string        `json:"name"`
	Status      people.Status `json:"status"`      // derived today
	MemberSince *string       `json:"memberSince"` // YYYY-MM-DD, the membership start
}

const applicationCols = `a.id, a.drive_id, a.full_name, a.email, a.phone, a.whatsapp, a.registration_no, a.department,
	a.session_year, a.blood_group, a.interests, a.other_interest, a.skills, a.comments, a.organising_help,
	a.status, a.rejection_reason, a.decided_at, coalesce(nullif(dec.name, ''), dec.email), a.person_id, a.created_at`

func scanApplication(sc interface{ Scan(...any) error }) (Application, error) {
	var x Application
	var interests, skills []string
	err := sc.Scan(&x.ID, &x.DriveID, &x.FullName, &x.Email, &x.Phone, &x.WhatsApp, &x.RegistrationNo, &x.Department,
		&x.Session, &x.BloodGroup, pg.Array(&interests), &x.OtherInterest, pg.Array(&skills), &x.Comments, &x.OrganisingHelp,
		&x.Status, &x.RejectionReason, &x.DecidedAt, &x.DecidedBy, &x.PersonID, &x.CreatedAt)
	if err != nil {
		return x, err
	}
	x.Interests = make([]Interest, len(interests))
	for i, v := range interests {
		x.Interests[i] = Interest(v)
	}
	x.Skills = skills
	if x.Skills == nil {
		x.Skills = []string{}
	}
	x.SessionLabel = sessionLabel(x.Session)
	x.CreatedAt = x.CreatedAt.UTC()
	if x.DecidedAt != nil {
		t := x.DecidedAt.UTC()
		x.DecidedAt = &t
	}
	return x, nil
}

// ListIn filters a drive's applications. Only the drive is required.
type ListIn struct {
	Drive          string             `query:"drive"`
	Status         *ApplicationStatus `query:"status"`
	Department     *Department        `query:"department"`
	Interest       *Interest          `query:"interest"`
	OrganisingHelp *bool              `query:"organisingHelp"` // true: only those who want to help organise
}

// Validate implements ekman.Validator.
func (in *ListIn) Validate(v *ekman.Validation) {
	v.Required("drive", in.Drive)
	v.Check(in.Drive == "" || pg.ValidID(in.Drive), "drive", "unknown drive")
	if in.Status != nil {
		v.OneOf("status", string(*in.Status), ApplicationStatus("").Enum()...)
	}
}

// where builds the filter, numbering parameters from 1.
func (in *ListIn) where() (string, []any) {
	conds, args := []string{"a.drive_id = $1"}, []any{in.Drive}
	add := func(cond string, arg any) {
		args = append(args, arg)
		conds = append(conds, strings.ReplaceAll(cond, "?", "$"+strconv.Itoa(len(args))))
	}
	if in.Status != nil {
		add("a.status = ?", string(*in.Status))
	}
	if in.Department != nil {
		add("a.department = ?", string(*in.Department))
	}
	if in.Interest != nil {
		add("? = ANY (a.interests)", string(*in.Interest))
	}
	if in.OrganisingHelp != nil {
		add("a.organising_help = ?", *in.OrganisingHelp)
	}
	return strings.Join(conds, " AND "), args
}

// queryApplications returns the matching applications, oldest first.
func (s *Service) queryApplications(ctx context.Context, where string, args ...any) ([]Application, error) {
	rows, err := s.db.Q(ctx).QueryContext(ctx, `SELECT `+applicationCols+` FROM membership_applications a
		LEFT JOIN accounts dec ON dec.id = a.decided_by
		WHERE `+where+` ORDER BY a.created_at, a.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Application{}
	for rows.Next() {
		x, err := scanApplication(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, s.addKnownPersons(ctx, out)
}

// addKnownPersons fills in the known-email hint.
func (s *Service) addKnownPersons(ctx context.Context, apps []Application) error {
	emails := make([]string, 0, len(apps))
	for _, x := range apps {
		emails = append(emails, x.Email)
	}
	known, err := s.people.ByEmails(ctx, emails)
	if err != nil {
		return err
	}
	for i, x := range apps {
		if p, ok := known[x.Email]; ok {
			apps[i].KnownPerson = &KnownPerson{ID: p.ID, Handle: p.Handle, Name: p.Name, Status: p.Status, MemberSince: p.MemberSince}
		}
	}
	return nil
}

// application returns one application, or a 404.
func (s *Service) application(ctx context.Context, id string) (Application, error) {
	if !pg.ValidID(id) {
		return Application{}, pg.NotFound("application")
	}
	apps, err := s.queryApplications(ctx, `a.id = $1`, id)
	if err != nil {
		return Application{}, err
	}
	if len(apps) == 0 {
		return Application{}, pg.NotFound("application")
	}
	return apps[0], nil
}

func (s *Service) getApplication(ctx context.Context, _ ekman.Caller, in *IDIn) (Application, error) {
	return s.application(ctx, in.ID)
}

func (s *Service) listApplications(ctx context.Context, _ ekman.Caller, in *ListIn) ([]Application, error) {
	where, args := in.where()
	return s.queryApplications(ctx, where, args...)
}

package membership

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/sakib412/ekman"
	"github.com/sakib412/ekman/db"
	"github.com/sakib412/ekman/mail"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/people"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/pg"
)

// Approval makes the Applicant a Member. Each application is approved in its own transaction:
// the Person is matched by email or created (people.Enrol), the application records the
// decision and the Person, and the approval email goes out after the commit.

func (s *Service) approve(ctx context.Context, c ekman.Caller, in *IDIn) (Application, error) {
	return s.approveOne(ctx, c, in.ID)
}

func (s *Service) approveOne(ctx context.Context, c ekman.Caller, id string) (Application, error) {
	if !pg.ValidID(id) {
		return Application{}, pg.NotFound("application")
	}
	var out Application
	err := s.db.Tx(ctx, func(ctx context.Context) error {
		var (
			e        people.Enrolment
			status   ApplicationStatus
			label    string
			blood    string
			regNo    string
			phone    string
			whatsApp *string
			skills   []string
		)
		err := s.db.Q(ctx).QueryRowContext(ctx, `
			SELECT a.status, a.email, a.full_name, a.department, a.session_year, a.skills, a.phone, a.whatsapp,
			       a.registration_no, a.blood_group, d.label
			  FROM membership_applications a JOIN membership_drives d ON d.id = a.drive_id
			 WHERE a.id = $1 FOR UPDATE OF a`, id).
			Scan(&status, &e.Email, &e.Name, &e.Department, &e.Batch, pg.Array(&skills), &phone, &whatsApp, &regNo, &blood, &label)
		if errors.Is(err, sql.ErrNoRows) {
			return pg.NotFound("application")
		}
		if err != nil {
			return err
		}
		if status != Pending {
			return errDecided()
		}
		e.Skills, e.Phone, e.WhatsApp, e.RegistrationNo, e.BloodGroup = skills, phone, whatsApp, regNo, people.BloodGroup(blood)
		personID, err := s.people.Enrol(ctx, e)
		if err != nil {
			return err
		}
		if _, err := s.db.Q(ctx).ExecContext(ctx, `
			UPDATE membership_applications SET status = 'approved', decided_by = $2, decided_at = now(), person_id = $3
			 WHERE id = $1`, id, accountID(c), personID); err != nil {
			return err
		}
		s.mailApproval(ctx, e.Email, e.Name, label)
		out, err = s.application(ctx, id)
		return err
	})
	return out, err
}

// ApproveManyIn approves many pending applications at once.
type ApproveManyIn struct {
	IDs []string `json:"ids"`
}

// maxBulk caps one bulk approval.
const maxBulk = 500

// Validate implements ekman.Validator.
func (in *ApproveManyIn) Validate(v *ekman.Validation) {
	v.Check(len(in.IDs) > 0, "ids", "pick at least one application")
	v.Check(len(in.IDs) <= maxBulk, "ids", fmt.Sprintf("at most %d applications at once", maxBulk))
}

// ApprovalOutcome is what happened to one application in a bulk approval.
type ApprovalOutcome string

// Approval outcomes.
const (
	OutcomeApproved       ApprovalOutcome = "approved"
	OutcomeAlreadyDecided ApprovalOutcome = "already_decided"
	OutcomeNotFound       ApprovalOutcome = "not_found"
	OutcomeFailed         ApprovalOutcome = "failed" // an unexpected error, logged; the application is unchanged
)

// Enum lists the values.
func (ApprovalOutcome) Enum() []string {
	return []string{"approved", "already_decided", "not_found", "failed"}
}

// ApprovalResult is one id's outcome. Application is the approved application, else null.
type ApprovalResult struct {
	ID          string          `json:"id"`
	Outcome     ApprovalOutcome `json:"outcome"`
	Application *Application    `json:"application"`
}

// approveMany approves each id on its own, so one bad id never blocks the rest: even an
// unexpected error is logged and recorded as that id's "failed" outcome, so the results of the
// ids already approved are never lost. Results are in the order of the ids.
func (s *Service) approveMany(ctx context.Context, c ekman.Caller, in *ApproveManyIn) ([]ApprovalResult, error) {
	out := make([]ApprovalResult, 0, len(in.IDs))
	for _, id := range in.IDs {
		x, err := s.approveOne(ctx, c, id)
		r := ApprovalResult{ID: id, Outcome: OutcomeApproved}
		var ee *ekman.Error
		switch {
		case err == nil:
			r.Application = &x
		case errors.As(err, &ee) && ee.Status == http.StatusNotFound:
			r.Outcome = OutcomeNotFound
		case errors.As(err, &ee) && ee.Status == http.StatusConflict:
			r.Outcome = OutcomeAlreadyDecided
		default:
			s.log.ErrorContext(ctx, "membership: bulk approval", "application", id, "err", err.Error())
			r.Outcome = OutcomeFailed
		}
		out = append(out, r)
	}
	return out, nil
}

// mailApproval welcomes the new Member after the commit, with a link to sign in. A mail failure
// never undoes the decision.
func (s *Service) mailApproval(ctx context.Context, email, name, label string) {
	if s.mail == nil {
		return
	}
	db.AfterCommit(ctx, func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		body := fmt.Sprintf("Hi %s,\n\nWelcome to Binary SUST! Your Membership Application in the %s has been "+
			"approved, and you are now a Member of the club.\n\nSign in with the Google account for this email "+
			"address (%s) to fill in your profile. Your profile stays hidden from the public site until you choose "+
			"to show it.\n\nSign in: %s/login\n\nBinary SUST\n", name, label, email, s.siteURL)
		msg := mail.Message{To: []string{email}, Subject: "Your Binary SUST Membership Application", Text: body}
		if err := s.mail.Send(ctx, msg); err != nil {
			s.log.ErrorContext(ctx, "membership: approval mail", "err", err.Error())
		}
	})
}

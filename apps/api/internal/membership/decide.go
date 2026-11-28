package membership

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sakib412/ekman"
	"github.com/sakib412/ekman/db"
	"github.com/sakib412/ekman/mail"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/pg"
)

// maxReason caps a rejection reason.
const maxReason = 500

// RejectIn rejects one pending application, with an optional reason the Applicant is told.
type RejectIn struct {
	ID     string  `path:"id"`
	Reason *string `json:"reason,omitempty"` // e.g. "Not a SUST student"; blank means none
}

// Validate implements ekman.Validator.
func (in *RejectIn) Validate(v *ekman.Validation) {
	if in.Reason != nil {
		r := strings.TrimSpace(*in.Reason)
		v.MaxLen("reason", r, maxReason)
		in.Reason = &r
		if r == "" {
			in.Reason = nil
		}
	}
}

// errDecided is the answer to deciding an application twice: decisions are final.
func errDecided() error {
	return ekman.Conflict("already_decided", "this Membership Application has already been decided")
}

func (s *Service) reject(ctx context.Context, c ekman.Caller, in *RejectIn) (Application, error) {
	if !pg.ValidID(in.ID) {
		return Application{}, pg.NotFound("application")
	}
	var out Application
	err := s.db.Tx(ctx, func(ctx context.Context) error {
		var email, name, label string
		err := s.db.Q(ctx).QueryRowContext(ctx, `
			UPDATE membership_applications a
			   SET status = 'rejected', rejection_reason = $2, decided_by = $3, decided_at = now()
			  FROM membership_drives d
			 WHERE a.id = $1 AND a.status = 'pending' AND d.id = a.drive_id
			RETURNING a.email, a.full_name, d.label`, in.ID, in.Reason, accountID(c)).Scan(&email, &name, &label)
		if errors.Is(err, sql.ErrNoRows) {
			if _, err := s.application(ctx, in.ID); err != nil {
				return err
			}
			return errDecided()
		}
		if err != nil {
			return err
		}
		s.mailRejection(ctx, email, name, label, in.Reason)
		out, err = s.application(ctx, in.ID)
		return err
	})
	return out, err
}

// mailRejection tells the Applicant, after the commit.
func (s *Service) mailRejection(ctx context.Context, email, name, label string, reason *string) {
	why := "This can happen for several reasons, for example if we could not confirm that you are a SUST student."
	if reason != nil {
		why = "Reason: " + *reason
	}
	body := fmt.Sprintf("Hi %s,\n\nThank you for applying to Binary SUST in the %s. We are not able to accept "+
		"your Membership Application.\n\n%s\n\nIf you think this is a mistake, you are welcome to apply again "+
		"while applications are open: %s/join\n\nBinary SUST\n", name, label, why, s.siteURL)
	s.mailDecision(ctx, "rejection", email, body)
}

// mailDecision emails the Applicant about a decision once the transaction in ctx commits, and
// logs a failure as "membership: <kind> mail". A mail failure never undoes the decision.
func (s *Service) mailDecision(ctx context.Context, kind, email, body string) {
	if s.mail == nil {
		return
	}
	db.AfterCommit(ctx, func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		msg := mail.Message{To: []string{email}, Subject: "Your Binary SUST Membership Application", Text: body}
		if err := s.mail.Send(ctx, msg); err != nil {
			s.log.ErrorContext(ctx, "membership: "+kind+" mail", "err", err.Error())
		}
	})
}

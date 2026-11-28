// Package membership holds Membership Drives and Membership Applications. An admin opens a
// drive for an intake; while it is open, students send applications from the public /join
// page without signing in. Whether a drive is open is served live (no-store), so opening or
// closing one needs no republish.
package membership

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/sakib412/ekman"
	"github.com/sakib412/ekman/db"
	"github.com/sakib412/ekman/mail"
	"github.com/sakib412/ekman/rbac"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/people"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/pg"
	"github.com/BinarySUST/binarysust-web/apps/api/internal/republish"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Review covers managing drives and viewing, deciding and exporting applications.
const Review rbac.Permission = "membership.review"

// Service is the membership module.
type Service struct {
	db      *db.DB
	people  *people.Service
	mail    mail.Sender
	siteURL string
	log     *slog.Logger
	now     func() time.Time
}

// New returns the membership service. m may be nil (no decision emails).
func New(d *db.DB, p *people.Service, m mail.Sender, siteURL string, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{db: d, people: p, mail: m, siteURL: strings.TrimSuffix(siteURL, "/"), log: log, now: time.Now}
}

// Module wires membership into the app.
func (s *Service) Module() ekman.Module {
	return ekman.Module{
		Name:        "membership",
		Migrations:  migrations,
		Permissions: []rbac.Permission{Review},
		Routes: func(r *ekman.Router) {
			// Public and live: the static /join page asks on load.
			ekman.Handle(r, "GET /membership/status", ekman.Public(), s.status,
				ekman.Use(noStore), ekman.Summary("Whether a Membership Drive is open, and the form's option lists"))
			ekman.Handle(r, "POST /membership/applications", ekman.Public(), s.apply,
				ekman.Use(noStore), republish.Skip(),
				ekman.Summary("Send a Membership Application to the open drive (409 when closed or already applied)"))

			// Dashboard. Drives are not on the public site, so they never republish.
			ekman.Handle(r, "GET /membership/drives", ekman.Requires(Review), s.listDrives,
				ekman.Use(noStore), ekman.Summary("Every Membership Drive, newest first"))
			ekman.Handle(r, "POST /membership/drives", ekman.Requires(Review), s.openDrive,
				republish.Skip(), ekman.Summary("Open a Membership Drive (409 while another is open)"))
			ekman.Handle(r, "POST /membership/drives/{id}/close", ekman.Requires(Review), s.closeDrive,
				ekman.Status(http.StatusOK), republish.Skip(), ekman.Summary("Close the open Membership Drive"))

			// Review. Applications hold private contact details: reviewers only, never cached.
			ekman.Handle(r, "GET /membership/applications", ekman.Requires(Review), s.listApplications,
				ekman.Use(noStore), ekman.Summary("A drive's Membership Applications, oldest first, with filters"))
			ekman.Handle(r, "GET /membership/applications/{id}", ekman.Requires(Review), s.getApplication,
				ekman.Use(noStore), ekman.Summary("One Membership Application"))
			r.Raw("GET /membership/applications.csv", ekman.Requires(Review), http.HandlerFunc(s.exportCSV),
				ekman.Summary("A drive's Membership Applications as CSV, with the list's filters"))
			// Approval can change a listed Person (status, name), so it republishes like other writes.
			ekman.Handle(r, "POST /membership/applications/{id}/approve", ekman.Requires(Review), s.approve,
				ekman.Status(http.StatusOK),
				ekman.Summary("Approve a pending Membership Application: make the Applicant a Member and email them (409 once decided)"))
			ekman.Handle(r, "POST /membership/applications/approve", ekman.Requires(Review), s.approveMany,
				ekman.Status(http.StatusOK),
				ekman.Summary("Approve many Membership Applications, each on its own, with a result per id"))
			ekman.Handle(r, "POST /membership/applications/{id}/reject", ekman.Requires(Review), s.reject,
				ekman.Status(http.StatusOK), republish.Skip(),
				ekman.Summary("Reject a pending Membership Application and email the Applicant (409 once decided)"))
		},
	}
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// ---- drives -------------------------------------------------------------------------------

// Drive is a Membership Drive.
type Drive struct {
	ID       string     `json:"id"`
	Label    string     `json:"label"`
	OpenedAt time.Time  `json:"openedAt"`
	ClosedAt *time.Time `json:"closedAt"` // null while open
}

const driveCols = `id, label, opened_at, closed_at`

func scanDrive(sc interface{ Scan(...any) error }) (Drive, error) {
	var d Drive
	if err := sc.Scan(&d.ID, &d.Label, &d.OpenedAt, &d.ClosedAt); err != nil {
		return d, err
	}
	d.OpenedAt = d.OpenedAt.UTC()
	if d.ClosedAt != nil {
		c := d.ClosedAt.UTC()
		d.ClosedAt = &c
	}
	return d, nil
}

// openNow returns the open drive, or nil.
func (s *Service) openNow(ctx context.Context) (*Drive, error) {
	d, err := scanDrive(s.db.Q(ctx).QueryRowContext(ctx, `SELECT `+driveCols+` FROM membership_drives WHERE closed_at IS NULL`))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *Service) listDrives(ctx context.Context, _ ekman.Caller, _ *struct{}) ([]Drive, error) {
	rows, err := s.db.Q(ctx).QueryContext(ctx, `SELECT `+driveCols+` FROM membership_drives ORDER BY opened_at DESC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Drive{}
	for rows.Next() {
		d, err := scanDrive(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// OpenDriveIn names the intake a new drive is for.
type OpenDriveIn struct {
	Label string `json:"label"`
}

// Validate implements ekman.Validator.
func (in *OpenDriveIn) Validate(v *ekman.Validation) {
	in.Label = strings.TrimSpace(in.Label)
	v.Required("label", in.Label)
	v.MaxLen("label", in.Label, 80)
}

func (s *Service) openDrive(ctx context.Context, c ekman.Caller, in *OpenDriveIn) (Drive, error) {
	d, err := scanDrive(s.db.Q(ctx).QueryRowContext(ctx, `
		INSERT INTO membership_drives (label, opened_by) VALUES ($1, $2) RETURNING `+driveCols,
		in.Label, accountID(c)))
	if pg.Unique(err) {
		return Drive{}, ekman.Conflict("drive_already_open", "a Membership Drive is already open; close it first")
	}
	return d, err
}

// IDIn is a path id.
type IDIn struct {
	ID string `path:"id"`
}

func (s *Service) closeDrive(ctx context.Context, c ekman.Caller, in *IDIn) (Drive, error) {
	if !pg.ValidID(in.ID) {
		return Drive{}, pg.NotFound("drive")
	}
	d, err := scanDrive(s.db.Q(ctx).QueryRowContext(ctx, `
		UPDATE membership_drives SET closed_at = now(), closed_by = $2
		 WHERE id = $1 AND closed_at IS NULL RETURNING `+driveCols, in.ID, accountID(c)))
	if !errors.Is(err, sql.ErrNoRows) {
		return d, err
	}
	var exists bool
	if err := s.db.Q(ctx).QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM membership_drives WHERE id = $1)`, in.ID).Scan(&exists); err != nil {
		return Drive{}, err
	}
	if !exists {
		return Drive{}, pg.NotFound("drive")
	}
	return Drive{}, ekman.Conflict("drive_closed", "this Membership Drive is already closed")
}

// accountID is the caller's account id for "who did it" columns, or nil when it is not one
// (tests may act as a made-up user).
func accountID(c ekman.Caller) *string {
	if id := c.UserID(); pg.ValidID(id) {
		return &id
	}
	return nil
}

// ---- public status ------------------------------------------------------------------------

// Status is what the public /join page asks on load.
type Status struct {
	Open    bool    `json:"open"`
	Label   *string `json:"label"` // the open drive's label, null when closed
	Options Options `json:"options"`
}

func (s *Service) status(ctx context.Context, _ ekman.Caller, _ *struct{}) (Status, error) {
	d, err := s.openNow(ctx)
	if err != nil {
		return Status{}, err
	}
	st := Status{Options: optionsAt(s.now())}
	if d != nil {
		st.Open, st.Label = true, &d.Label
	}
	return st, nil
}

package membership

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/sakib412/ekman"
)

// exportCSV writes the same filtered list as GET /membership/applications, for spreadsheets.
func (s *Service) exportCSV(w http.ResponseWriter, r *http.Request) {
	in, err := listInFrom(r)
	if err != nil {
		ekman.WriteError(w, r, err)
		return
	}
	where, args := in.where()
	apps, err := s.queryApplications(r.Context(), where, args...)
	if err != nil {
		ekman.WriteError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="membership-applications.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "full_name", "email", "phone", "whatsapp", "registration_no", "department",
		"department_code", "session", "blood_group", "interests", "other_interest", "skills", "comments",
		"organising_help", "status", "rejection_reason", "decided_by", "decided_at", "person_id", "applied_at"})
	for _, x := range apps {
		_ = cw.Write([]string{x.ID, csvSafe(x.FullName), x.Email, deref(x.Phone), deref(x.WhatsApp), deref(x.RegistrationNo),
			departmentName(x.Department), string(x.Department), fmt.Sprintf("%d-%02d", x.Session, (x.Session+1)%100),
			deref(x.BloodGroup), strings.Join(textArray(x.Interests), "; "), csvSafe(x.OtherInterest),
			csvSafe(strings.Join(x.Skills, "; ")), csvSafe(x.Comments), yesNo(x.OrganisingHelp), string(x.Status),
			csvSafe(deref(x.RejectionReason)), csvSafe(deref(x.DecidedBy)), timeOrEmpty(x.DecidedAt), deref(x.PersonID),
			x.CreatedAt.Format(time.RFC3339)})
	}
	cw.Flush()
}

// listInFrom reads ListIn from the query string, as the JSON route's binding does.
func listInFrom(r *http.Request) (*ListIn, error) {
	q := r.URL.Query()
	in := &ListIn{Drive: q.Get("drive")}
	if v := q.Get("status"); v != "" {
		st := ApplicationStatus(v)
		in.Status = &st
	}
	if v := q.Get("department"); v != "" {
		d := Department(v)
		in.Department = &d
	}
	if v := q.Get("interest"); v != "" {
		i := Interest(v)
		in.Interest = &i
	}
	var val ekman.Validation
	if v := q.Get("organisingHelp"); v != "" {
		b, err := strconv.ParseBool(v)
		val.Check(err == nil, "organisingHelp", "use true or false")
		in.OrganisingHelp = &b
	}
	in.Validate(&val)
	return in, val.Err()
}

// csvSafe stops spreadsheet formula injection from applicant-typed text.
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func deref[T ~string](s *T) string {
	if s == nil {
		return ""
	}
	return string(*s)
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func timeOrEmpty(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}

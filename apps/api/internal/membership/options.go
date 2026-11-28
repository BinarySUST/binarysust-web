package membership

import (
	"fmt"
	"slices"
	"time"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/people"
)

// The form's reference lists live here, in code, and reach the static /join page through the
// live status endpoint, so changing one needs no site rebuild.

// Option is one choice in a dropdown or checklist: the stored value and what the form shows.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Department is a SUST department code.
type Department string

// DepartmentOption is a department choice with the school it belongs to, so the form can
// group the list by school.
type DepartmentOption struct {
	Value  string `json:"value"`
	Label  string `json:"label"`
	School string `json:"school"`
}

const (
	schoolAgriculture = "Agriculture and Mineral Sciences"
	schoolApplied     = "Applied Sciences and Technology"
	schoolLife        = "Life Sciences"
	schoolManagement  = "Management and Business Administration"
	schoolPhysical    = "Physical Sciences"
	schoolSocial      = "Social Sciences"
	instituteICT      = "Institute of Information and Communication Technology"
)

// departments are SUST's 27 departments (Wikipedia "Schools and departments", citing SUST
// University Facts), grouped by school and alphabetical within each, plus Software Engineering,
// which IICT runs as an undergraduate department.
var departments = []DepartmentOption{
	{"FES", "Forestry and Environmental Science", schoolAgriculture},
	{"ARC", "Architecture", schoolApplied},
	{"CEP", "Chemical Engineering and Polymer Science", schoolApplied},
	{"CEE", "Civil and Environmental Engineering", schoolApplied},
	{"CSE", "Computer Science and Engineering", schoolApplied},
	{"EEE", "Electrical and Electronic Engineering", schoolApplied},
	{"FET", "Food Engineering and Tea Technology", schoolApplied},
	{"IPE", "Industrial and Production Engineering", schoolApplied},
	{"MEE", "Mechanical Engineering", schoolApplied},
	{"PME", "Petroleum and Mining Engineering", schoolApplied},
	{"BMB", "Biochemistry and Molecular Biology", schoolLife},
	{"GEB", "Genetic Engineering and Biotechnology", schoolLife},
	{"BBA", "Business Administration", schoolManagement},
	{"CHE", "Chemistry", schoolPhysical},
	{"GEE", "Geography and Environment", schoolPhysical},
	{"MAT", "Mathematics", schoolPhysical},
	{"OCG", "Oceanography", schoolPhysical},
	{"PHY", "Physics", schoolPhysical},
	{"STA", "Statistics", schoolPhysical},
	{"ANP", "Anthropology", schoolSocial},
	{"BNG", "Bangla", schoolSocial},
	{"ECO", "Economics", schoolSocial},
	{"ENG", "English", schoolSocial},
	{"PSS", "Political Studies", schoolSocial},
	{"PAD", "Public Administration", schoolSocial},
	{"SCW", "Social Work", schoolSocial},
	{"SOC", "Sociology", schoolSocial},
	{"SWE", "Software Engineering", instituteICT},
}

// Enum lists the values.
func (Department) Enum() []string {
	out := make([]string, len(departments))
	for i, d := range departments {
		out[i] = d.Value
	}
	return out
}

// departmentName is the department's full name, or the code itself for a code no longer listed.
func departmentName(code Department) string {
	for _, d := range departments {
		if d.Value == string(code) {
			return d.Label
		}
	}
	return string(code)
}

// Interest is a field of interest from the fixed list.
type Interest string

var interests = []Option{
	{"competitive_programming", "Competitive programming"},
	{"web_development", "Web development"},
	{"mobile_development", "Mobile app development"},
	{"machine_learning", "Machine learning and AI"},
	{"data_science", "Data science"},
	{"cybersecurity", "Cybersecurity"},
	{"ui_ux_design", "UI/UX design"},
	{"game_development", "Game development"},
	{"cloud_devops", "Cloud and DevOps"},
	{"embedded_iot", "Embedded systems and IoT"},
	{"open_source", "Open source"},
	{"research", "Research"},
}

// Enum lists the values.
func (Interest) Enum() []string { return values(interests) }

// Session is a SUST session, stored as its start year: 2026 is "2026-27".
type Session struct {
	Year  int    `json:"year"`
	Label string `json:"label"`
}

// sessionLabel is how a session is written: 2026 is "2026-27". The form, the review list and the
// CSV export all show it this way.
func sessionLabel(year int) string { return fmt.Sprintf("%d-%02d", year, (year+1)%100) }

// sessionSpan is how many sessions before the current one the form accepts.
const sessionSpan = 6

// sessions is the current session (by the year in Dhaka) and the six before it, newest first.
func sessions(now time.Time) []Session {
	year := now.In(people.Dhaka).Year()
	out := make([]Session, 0, sessionSpan+1)
	for y := year; y >= year-sessionSpan; y-- {
		out = append(out, Session{Year: y, Label: sessionLabel(y)})
	}
	return out
}

func sessionOK(year int, now time.Time) bool {
	cur := now.In(people.Dhaka).Year()
	return year <= cur && year >= cur-sessionSpan
}

// Options are the form's reference lists.
type Options struct {
	Departments []DepartmentOption  `json:"departments"`
	Sessions    []Session           `json:"sessions"`
	Interests   []Option            `json:"interests"`
	BloodGroups []people.BloodGroup `json:"bloodGroups"`
}

func optionsAt(now time.Time) Options {
	var groups []people.BloodGroup
	for _, g := range people.BloodGroup("").Enum() {
		groups = append(groups, people.BloodGroup(g))
	}
	return Options{Departments: slices.Clone(departments), Sessions: sessions(now),
		Interests: slices.Clone(interests), BloodGroups: groups}
}

func values(opts []Option) []string {
	out := make([]string, len(opts))
	for i, o := range opts {
		out[i] = o.Value
	}
	return out
}

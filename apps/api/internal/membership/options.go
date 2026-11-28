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

var departments = []Option{
	{"ARC", "Architecture"},
	{"CEE", "Civil and Environmental Engineering"},
	{"CEP", "Chemical Engineering and Polymer Science"},
	{"CSE", "Computer Science and Engineering"},
	{"EEE", "Electrical and Electronic Engineering"},
	{"FET", "Food Engineering and Tea Technology"},
	{"IPE", "Industrial and Production Engineering"},
	{"MEE", "Mechanical Engineering"},
	{"PME", "Petroleum and Mining Engineering"},
	{"SWE", "Software Engineering"},
	{"CHE", "Chemistry"},
	{"GEE", "Geography and Environment"},
	{"MAT", "Mathematics"},
	{"OCG", "Oceanography"},
	{"PHY", "Physics"},
	{"STA", "Statistics"},
	{"BMB", "Biochemistry and Molecular Biology"},
	{"FES", "Forestry and Environmental Science"},
	{"GEB", "Genetic Engineering and Biotechnology"},
	{"ANP", "Anthropology"},
	{"ECO", "Economics"},
	{"PAD", "Public Administration"},
	{"POL", "Political Studies"},
	{"SCW", "Social Work"},
	{"SOC", "Sociology"},
	{"BAN", "Bangla"},
	{"ENG", "English"},
	{"BUS", "Business Administration"},
}

// Enum lists the values.
func (Department) Enum() []string { return values(departments) }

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

// BloodGroup is one of the eight ABO/Rh groups.
type BloodGroup string

// Enum lists the values.
func (BloodGroup) Enum() []string { return []string{"A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"} }

// Session is a SUST session, stored as its start year: 2026 is "2026-27".
type Session struct {
	Year  int    `json:"year"`
	Label string `json:"label"`
}

// sessionSpan is how many sessions before the current one the form accepts.
const sessionSpan = 6

// sessions is the current session (by the year in Dhaka) and the six before it, newest first.
func sessions(now time.Time) []Session {
	year := now.In(people.Dhaka).Year()
	out := make([]Session, 0, sessionSpan+1)
	for y := year; y >= year-sessionSpan; y-- {
		out = append(out, Session{Year: y, Label: fmt.Sprintf("%d-%02d", y, (y+1)%100)})
	}
	return out
}

func sessionOK(year int, now time.Time) bool {
	cur := now.In(people.Dhaka).Year()
	return year <= cur && year >= cur-sessionSpan
}

// Options are the form's reference lists.
type Options struct {
	Departments []Option     `json:"departments"`
	Sessions    []Session    `json:"sessions"`
	Interests   []Option     `json:"interests"`
	BloodGroups []BloodGroup `json:"bloodGroups"`
}

func optionsAt(now time.Time) Options {
	var groups []BloodGroup
	for _, g := range BloodGroup("").Enum() {
		groups = append(groups, BloodGroup(g))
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

package cmd

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// acceptanceReport mirrors the JSON report contract of schema version 2. It is the
// only place the acceptance suite knows the field names.
type acceptanceReport struct {
	Blocked   bool                  `json:"blocked"`
	Files     []acceptanceFile      `json:"files"`
	Uncovered []acceptanceUncovered `json:"uncovered"`
	Warnings  []string              `json:"warnings"`
}

type acceptanceFile struct {
	Path  string           `json:"path"`
	Units []acceptanceUnit `json:"units"`
}

type acceptanceUnit struct {
	Name        string                 `json:"name"`
	Kind        string                 `json:"kind"`
	Files       []string               `json:"files"`
	Line        int                    `json:"line"`
	Side        string                 `json:"side"`
	Limit       int                    `json:"limit"`
	Total       int                    `json:"total"`
	Status      string                 `json:"status"`
	Items       []acceptanceItem       `json:"items"`
	Occurrences []acceptanceOccurrence `json:"occurrences"`
}

type acceptanceItem struct {
	ID       string `json:"id"`
	Count    int    `json:"count"`
	Points   int    `json:"points"`
	Subtotal int    `json:"subtotal"`
}

type acceptanceOccurrence struct {
	Item  string `json:"item"`
	Path  string `json:"path"`
	Line  int    `json:"line"`
	Count int    `json:"count"`
}

type acceptanceUncovered struct {
	Construct string `json:"construct"`
	Count     int    `json:"count"`
	Reason    string `json:"reason"`
	Question  string `json:"question"`
	Example   struct {
		Path string `json:"path"`
		Line int    `json:"line"`
	} `json:"example"`
}

// units lists every unit of the report in file order.
func (r acceptanceReport) units() []acceptanceUnit {
	var out []acceptanceUnit
	for _, f := range r.Files {
		out = append(out, f.Units...)
	}
	return out
}

// unit returns the one unit named name and fails the test without it.
func (run acceptanceRun) unit(t *testing.T, name string) acceptanceUnit {
	t.Helper()
	var names []string
	for _, u := range run.report.units() {
		if u.Name == name {
			return u
		}
		names = append(names, u.Name)
	}
	require.Failf(t, "unit not found", "no unit %q; units: %s\nstderr: %s",
		name, strings.Join(names, ", "), run.stderr)
	return acceptanceUnit{}
}

// hasUnit reports whether the report holds a unit named name.
func (run acceptanceRun) hasUnit(name string) bool {
	for _, u := range run.report.units() {
		if u.Name == name {
			return true
		}
	}
	return false
}

// count is the breakdown count of item in the unit, 0 when it is absent.
func (u acceptanceUnit) count(item string) int {
	for _, i := range u.Items {
		if i.ID == item {
			return i.Count
		}
	}
	return 0
}

// occurrencesOf lists the occurrences of item in the unit.
func (u acceptanceUnit) occurrencesOf(item string) []acceptanceOccurrence {
	var out []acceptanceOccurrence
	for _, o := range u.Occurrences {
		if o.Item == item {
			out = append(out, o)
		}
	}
	return out
}

// uncovered returns the uncovered entry of construct, and whether it exists.
func (r acceptanceReport) uncovered(construct string) (acceptanceUncovered, bool) {
	for _, u := range r.Uncovered {
		if u.Construct == construct {
			return u, true
		}
	}
	return acceptanceUncovered{}, false
}

// outsideTypes is the name of the unit that holds the code outside types.
func outsideTypes(path string) string {
	return path + " (outside types)"
}

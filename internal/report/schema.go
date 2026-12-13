package report

import (
	"encoding/xml"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// Report is the document every format renders and the schema of the json
// and xml outputs. It is the run seen from outside: where it ran, what it
// measured, what no item covers, and how long it took.
type Report struct {
	XMLName xml.Name `json:"-" xml:"report"`
	// Root is the directory every path is relative to.
	Root string `json:"root" xml:"root,attr"`
	// Blocked is true when the result must fail the command.
	Blocked bool `json:"blocked" xml:"blocked,attr"`
	// Filter says which units the document lists: "violations" for the
	// units above or at their limit, "all" for every reported unit. The
	// summary always counts the whole run.
	Filter string `json:"filter" xml:"filter,attr"`
	// Explain is true when every listed unit carries its occurrences.
	Explain bool `json:"explain" xml:"explain,attr"`
	// Partial is true when the timeout elapsed before every file was
	// analyzed.
	Partial bool `json:"partial" xml:"partial,attr"`
	// ElapsedMS is the wall-clock time of the run in milliseconds.
	ElapsedMS int64 `json:"elapsed_ms" xml:"elapsed_ms,attr"`
	// Files are the declaration files of the listed units, in path order,
	// and the files with warnings.
	Files []File `json:"files" xml:"files>file"`
	// Uncovered lists the constructs no configured item covers and the
	// doubts. It counts every unit, listed or not.
	Uncovered []Uncovered `json:"uncovered" xml:"uncovered>construct"`
	// Warnings concern the run rather than one file.
	Warnings []string `json:"warnings,omitempty" xml:"warnings>warning,omitempty"`
	// Summary counts what the reader wants first.
	Summary Summary `json:"summary" xml:"summary"`
}

// File groups the units declared in one file. A file with warnings and no
// units was skipped.
type File struct {
	Path     string   `json:"path"               xml:"path,attr"`
	Language string   `json:"language"           xml:"language,attr"`
	Units    []Unit   `json:"units"              xml:"units>unit"`
	Warnings []string `json:"warnings,omitempty" xml:"warnings>warning,omitempty"`
}

// Unit is one measured unit after points and limits were applied.
type Unit struct {
	Name string `json:"name" xml:"name,attr"`
	// Kind is the declaration kind, "outside_types" or "file".
	Kind string `json:"kind" xml:"kind,attr"`
	// Files are the files of the unit, the declaration file first.
	Files []string `json:"files" xml:"files>file"`
	Line  int      `json:"line"  xml:"line,attr"`
	Col   int      `json:"col"   xml:"col,attr"`
	// Side is "production" or "test".
	Side  string `json:"side"  xml:"side,attr"`
	Limit int    `json:"limit" xml:"limit,attr"`
	Total int    `json:"total" xml:"total,attr"`
	// Status is "violation", "at_limit" or "ok".
	Status string `json:"status" xml:"status,attr"`
	// Items is the breakdown in canonical item order: every item that
	// counts for the unit, an item that never occurred with count 0.
	Items []Item `json:"items" xml:"items>item"`
	// Occurrences are nil unless the document explains itself; an
	// explained unit that counted nothing carries an empty list.
	Occurrences *[]Occurrence `json:"occurrences,omitempty" xml:"occurrences>occurrence,omitempty"`
}

// constructs are the unit's occurrences, none when not explained.
func (u Unit) constructs() []Occurrence {
	if u.Occurrences == nil {
		return nil
	}
	return *u.Occurrences
}

// Item is one line of the breakdown: Count x Points = Subtotal.
type Item struct {
	ID       string `json:"id"       xml:"id,attr"`
	Count    int    `json:"count"    xml:"count,attr"`
	Points   int    `json:"points"   xml:"points,attr"`
	Subtotal int    `json:"subtotal" xml:"subtotal,attr"`
}

// Occurrence is one counted construct of a unit. Positions are 1-based and
// EndLine and EndCol point just past the construct, like an editor range.
type Occurrence struct {
	Item    string `json:"item"     xml:"item,attr"`
	Path    string `json:"path"     xml:"path,attr"`
	Line    int    `json:"line"     xml:"line,attr"`
	Col     int    `json:"col"      xml:"col,attr"`
	EndLine int    `json:"end_line" xml:"end_line,attr"`
	EndCol  int    `json:"end_col"  xml:"end_col,attr"`
	Count   int    `json:"count"    xml:"count,attr"`
	// Points is Count times the points of the item: what the construct
	// added to Unit.Total.
	Points int `json:"points" xml:"points,attr"`
}

// Uncovered is one construct no configured item covers, or one kind of
// doubt, with its count over the run and its first example.
type Uncovered struct {
	Language  string   `json:"language"  xml:"language,attr"`
	Construct string   `json:"construct" xml:"construct,attr"`
	Count     int      `json:"count"     xml:"count,attr"`
	Example   Location `json:"example"   xml:"example"`
	// Reason is "not_covered" or "doubt".
	Reason   string `json:"reason"             xml:"reason,attr"`
	Question string `json:"question,omitempty" xml:"question,attr,omitempty"`
}

// Location is a file position.
type Location struct {
	Path string `json:"path" xml:"path,attr"`
	Line int    `json:"line" xml:"line,attr"`
}

// Summary counts the whole run.
type Summary struct {
	Units      int `json:"units"      xml:"units,attr"`
	Violations int `json:"violations" xml:"violations,attr"`
	AtLimit    int `json:"at_limit"   xml:"at_limit,attr"`
}

// newReport turns a run into the document every format renders. Only the
// units opts lists reach the document; a file left without a listed unit and
// without a warning is dropped. The summary and the uncovered list are read
// from the run itself, so filtering never changes what was measured.
func newReport(res analyze.RunResult, opts Options) Report {
	files := make([]File, 0, len(res.Files))
	for _, f := range res.Files {
		if units := listedUnits(f, opts); len(units) > 0 || len(f.Warnings) > 0 {
			files = append(files, newFile(f, units, opts))
		}
	}
	return Report{
		Root: res.Root, Blocked: res.Blocked, Filter: filterName(opts), Explain: opts.Explain,
		Partial: res.Partial, ElapsedMS: res.Elapsed.Milliseconds(), Files: files,
		Uncovered: newUncovered(res.Uncovered), Warnings: res.Warnings,
		Summary: Summary{Units: res.UnitCount(), Violations: res.Violations(), AtLimit: res.AtLimit()},
	}
}

// newFile turns one file into its document entry, listing the units the
// filter kept.
func newFile(f analyze.FileReport, listed []analyze.UnitReport, opts Options) File {
	units := make([]Unit, 0, len(listed))
	for _, u := range listed {
		units = append(units, newUnit(u, opts))
	}
	return File{Path: f.Path, Language: string(f.Language), Units: units, Warnings: f.Warnings}
}

// newUnit turns one scored unit into its document entry.
func newUnit(u analyze.UnitReport, opts Options) Unit {
	return Unit{
		Name: u.Name, Kind: u.Kind, Files: u.Files, Line: u.Line, Col: u.Col,
		Side: string(u.Side), Limit: u.Limit, Total: u.Total, Status: string(u.Status),
		Items: newItems(u.Items), Occurrences: newOccurrences(u, opts),
	}
}

func newItems(items []analyze.ItemScore) []Item {
	out := make([]Item, len(items))
	for i, s := range items {
		out[i] = Item{ID: string(s.Item), Count: s.Count, Points: s.Points, Subtotal: s.Subtotal}
	}
	return out
}

// newOccurrences lists the occurrences opts asks for: nil unless Explain
// is set, and an empty list for an explained unit that counted nothing.
func newOccurrences(u analyze.UnitReport, opts Options) *[]Occurrence {
	if !opts.Explain {
		return nil
	}
	out := make([]Occurrence, 0, len(u.Occurrences))
	for _, o := range u.Occurrences {
		out = append(out, newOccurrence(o))
	}
	return &out
}

func newOccurrence(o analyze.OccurrenceReport) Occurrence {
	return Occurrence{
		Item: string(o.Item), Path: o.Path, Line: o.Line, Col: o.Col,
		EndLine: o.EndLine, EndCol: o.EndCol, Count: o.Count, Points: o.Points,
	}
}

func newUncovered(list []analyze.Uncovered) []Uncovered {
	out := make([]Uncovered, len(list))
	for i, u := range list {
		out[i] = Uncovered{
			Language: string(u.Language), Construct: string(u.Construct), Count: u.Count,
			Example: Location{Path: u.Example.Path, Line: u.Example.Line}, Reason: u.Reason, Question: u.Question,
		}
	}
	return out
}

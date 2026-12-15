package analyze

import (
	"time"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// Status is the verdict of one unit against its limit.
type Status string

// Unit statuses.
const (
	StatusViolation Status = "violation"
	StatusAtLimit   Status = "at_limit"
	StatusOK        Status = "ok"
)

// statusOf compares a total with its limit.
func statusOf(total, limit int) Status {
	switch {
	case total > limit:
		return StatusViolation
	case total == limit:
		return StatusAtLimit
	default:
		return StatusOK
	}
}

// Uncovered reasons.
const (
	ReasonNotCovered = "not_covered"
	ReasonDoubt      = "doubt"
)

// Request is everything a run needs.
type Request struct {
	// Root is the directory the walk starts from and every path is relative
	// to: the directory of the configuration file.
	Root string
	// Config is the loaded, validated configuration.
	Config *config.Config
	// Languages is the registry; only the languages present in
	// Config.Items are analyzed.
	Languages []Language
	// Paths narrows the run to these files and directories, slash-separated
	// and relative to Root. Empty means the whole tree under Root. A file
	// named here must exist, belong to a configured language and pass the
	// include/exclude patterns; a directory is walked like Root would be.
	Paths []string
	// SkipUnclaimed drops a file in Paths that no configured language
	// claims or that the patterns exclude, instead of failing the run. A
	// caller that did not choose the files, such as a pre-commit hook fed
	// by git, sets it; an editor naming a saved file wants the error.
	SkipUnclaimed bool
}

// RunResult is the outcome of one run over a project.
type RunResult struct {
	// Root is the directory every path is relative to.
	Root string
	// Blocked is true when the result has violations and the configured
	// enforcement blocks on them.
	Blocked bool
	// Files are the declaration files of the reported units, in path order,
	// plus every file with a warning.
	Files []FileReport
	// Uncovered lists the constructs no configured item covers and the
	// doubts, one entry per language and construct.
	Uncovered []Uncovered
	// Warnings concern the run rather than one file.
	Warnings []string
	// Partial is true when the timeout elapsed before every file was
	// analyzed; Files then holds what was finished in time.
	Partial bool
	// Elapsed is the wall-clock time of the run.
	Elapsed time.Duration
}

// FileReport groups the units declared in one file.
type FileReport struct {
	// Path is slash-separated and relative to RunResult.Root.
	Path     string
	Language config.Language
	// Units are the units declared in this file, in source order.
	Units []UnitReport
	// Warnings are the analyzer's findings for this file; a file with a
	// warning and no units was skipped.
	Warnings []string
}

// UnitReport is one unit after points and limits have been applied.
type UnitReport struct {
	Name string
	Kind string
	// Files are the files of the unit, the declaration file first.
	Files []string
	// Line and Col locate the unit, 1-based.
	Line, Col int
	Side      config.Side
	Limit     int
	Total     int
	Status    Status
	// Items is the breakdown, in canonical item order.
	Items []ItemScore
	// Occurrences are the counted constructs, in file and source order.
	Occurrences []OccurrenceReport
}

// ItemScore is one line of the breakdown: Count x Points = Subtotal.
type ItemScore struct {
	Item     config.ItemID
	Count    int
	Points   int
	Subtotal int
}

// OccurrenceReport is one Occurrence with the points it adds: its Count
// times the points of its item.
type OccurrenceReport struct {
	Occurrence
	Points int
}

// Uncovered is one construct that no configured item covers, or one kind
// of doubt.
type Uncovered struct {
	Language  config.Language
	Construct config.ConstructID
	Count     int
	Example   Location
	// Reason is ReasonNotCovered or ReasonDoubt.
	Reason string
	// Question is set for a doubt.
	Question string
}

// Location is a file position.
type Location struct {
	Path string
	Line int
}

// Violations counts the units above their limit.
func (r RunResult) Violations() int {
	return r.countStatus(StatusViolation)
}

// AtLimit counts the units exactly at their limit.
func (r RunResult) AtLimit() int {
	return r.countStatus(StatusAtLimit)
}

// UnitCount counts every reported unit.
func (r RunResult) UnitCount() int {
	n := 0
	for _, f := range r.Files {
		n += len(f.Units)
	}
	return n
}

func (r RunResult) countStatus(s Status) int {
	n := 0
	for _, f := range r.Files {
		for _, u := range f.Units {
			if u.Status == s {
				n++
			}
		}
	}
	return n
}

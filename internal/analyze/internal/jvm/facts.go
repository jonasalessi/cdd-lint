package jvm

import (
	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// File is what Collect learned about one Java or Kotlin file and what
// Resolve reads back: the package, the imports, one Segment per top-level
// declaration, and the constructs seen and doubted in the file.
type File struct {
	Package   string
	Imports   []Import
	Segments  []*Segment
	Sightings []analyze.Sighting
	Doubts    []analyze.Doubt
}

// Segment is one top-level declaration with everything it nests: a type,
// or one piece of code outside types. Resolve groups segments into units by
// the unit mode, so a segment never decides which unit it belongs to.
type Segment struct {
	// Type is true for a top-level type; Name and Kind are set only then.
	Type       bool
	Name, Kind string
	Line, Col  int
	// Occurrences are the counted constructs that need no project table.
	Occurrences []analyze.Occurrence
	// Refs are the names that may reference a type, in source order.
	Refs []Ref
	// Supers are the class supertypes that are inheritance when they
	// resolve to a project type. Each one is in Refs too.
	Supers []Ref
	// BareSupers are the supertypes of a Kotlin class written without a
	// constructor call: inheritance when they resolve to a project class,
	// an interface otherwise. Each one is in Refs too.
	BareSupers []Ref
	// Local are the type names that resolve to the segment itself: its own
	// name, its nested and local types, and its type parameters.
	Local Names
	// Classes are the names among Local that declare a class.
	Classes Names
	// Bound are the names of variables, parameters and fields, which shadow
	// a type of the same name in an expression.
	Bound Names
}

// NewSegment returns an empty segment located at at.
func NewSegment(at treesitter.Span) *Segment {
	return &Segment{Line: at.Line, Col: at.Col, Local: Names{}, Classes: Names{}, Bound: Names{}}
}

// Form says where a name is written, which decides what it may name.
type Form uint8

const (
	// FormType is a position where only a type stands.
	FormType Form = iota
	// FormExpression is the qualifier of a member access: a type, or a
	// variable that shadows it.
	FormExpression
	// FormCall is a Kotlin callee: a constructor or a function.
	FormCall
)

// Ref is a name that may reference a type: its dotted segments as written,
// where it is written, and its range.
type Ref struct {
	Segments []string
	Form     Form
	At       treesitter.Span
}

// Import is one import statement. Binding is the local name a single-type
// import introduces: the alias, or the last segment of Path.
type Import struct {
	Path     string
	Binding  string
	Static   bool
	OnDemand bool
	At       treesitter.Span
}

// Names is a set of simple names.
type Names map[string]struct{}

// Add puts name in the set.
func (n Names) Add(name string) {
	n[name] = struct{}{}
}

// Has reports whether name is in the set.
func (n Names) Has(name string) bool {
	_, ok := n[name]
	return ok
}

// merge adds every name of other.
func (n Names) merge(other Names) {
	for name := range other {
		n.Add(name)
	}
}

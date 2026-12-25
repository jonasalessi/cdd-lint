// Package analyze is the language-agnostic analysis pipeline: the two-step
// contract every language analyzer implements, the types a run produces,
// and the run that turns a configuration plus a source tree into weighed,
// limited units. Analyzers count; the pipeline weighs, limits and reports.
package analyze

import (
	"context"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// Options is the only configuration-derived knowledge an analyzer receives.
type Options struct {
	// Root is the absolute project root, e.g. where tsconfig.json lives.
	Root string
	// InternalPrefixes are the import specifier prefixes that are internal
	// to the project, from internal_coupling.packages plus
	// LanguageSpec.DetectPackages when auto_detect is on.
	InternalPrefixes []string
}

// Language pairs the data side of a language with its analyzer constructor.
// A nil NewAnalyzer means the language has no analyzer yet; a run that meets
// a file of that language reports an error, never zero ICPs.
type Language struct {
	Spec        config.LanguageSpec
	NewAnalyzer func(Options) Analyzer
	// NewRun, when set, is called once per run and returns the constructor
	// the workers of that run use in place of NewAnalyzer, so what they
	// share, such as a configuration file of the project, is read once.
	NewRun func(Options) func(Options) Analyzer
}

// Analyzer reads the files of one language in two steps. Implementations
// never read the configuration: points, sides, limits and enforcement are
// applied by the pipeline.
//
// An Analyzer is used by one goroutine at a time; the pipeline builds one per
// worker through Language.NewAnalyzer, or through the constructor
// Language.NewRun returns. An implementation that holds native
// resources also implements io.Closer, and the pipeline closes it when the
// worker exits.
type Analyzer interface {
	// Collect reads one file. With Full false only Facts.Declarations and
	// Facts.MemberOwners are needed (declaration-only pass of a narrowed run).
	Collect(ctx context.Context, in CollectInput) (Facts, error)
	// Resolve turns the facts of one fully collected file into units, using
	// the project table of this language. ctx carries the deadline of the
	// run or, when that passed during Collect, one a tenth of the timeout
	// later: a Resolve that ctx ends before it finishes returns the error
	// of ctx, and the run reports the file as not analyzed.
	Resolve(ctx context.Context, facts Facts, rc ResolveContext) (FileResult, error)
}

// OversizedSkipper is an optional interface an Analyzer implements when an
// oversized regular file can be identified as passed over from its leading
// bytes alone (such as a generated file). When reading a measured file fails
// with regularfile.ErrTooLarge, the pipeline reads a bounded prefix and
// passes over the file if SkipOversized returns true.
type OversizedSkipper interface {
	SkipOversized(path string, head []byte) bool
}

// CollectInput is one file to collect.
type CollectInput struct {
	// Path is slash-separated and relative to the config root.
	Path string
	Src  []byte
	Full bool
}

// Facts is what Collect learned about one file.
type Facts struct {
	Path string
	// Declarations feed the project table.
	Declarations []Declaration
	// MemberOwners are the types, maybe declared elsewhere, that this file
	// adds members to (Go receivers).
	MemberOwners []UnitKey
	// Warnings are non-fatal findings; a file with a syntax error has no
	// units.
	Warnings []string
	// Private holds language-private facts; Resolve reads them back.
	Private any
}

// DeclKind is the kind of a project declaration.
type DeclKind string

// Declaration kinds.
const (
	DeclType     DeclKind = "type"
	DeclFunction DeclKind = "function"
	// DeclConstant is a module-level const, var or val.
	DeclConstant DeclKind = "constant"
	// DeclReexport is a TypeScript re-export of Name (or "*"); Ref holds
	// the raw specifier.
	DeclReexport DeclKind = "reexport"
)

// Declaration is one entry of the project table.
type Declaration struct {
	// Scope is language-defined: the Go, Java or Kotlin package path, or the
	// TypeScript file path.
	Scope string
	Name  string
	Kind  DeclKind
	// File is set by the pipeline when it builds the table.
	File string
	// Ref is a language-defined extra, such as a re-export specifier.
	Ref string
}

// UnitKey identifies a type unit across files.
type UnitKey struct {
	Scope string
	Name  string
}

// ResolveContext is what Resolve receives besides the facts.
type ResolveContext struct {
	Table *Table
	Mode  config.UnitMode
	// SideOf returns SideProduction or SideTest for any project file.
	SideOf func(path string) config.Side
}

// FileResult is the outcome of resolving one file.
type FileResult struct {
	Units []Unit
	// Sightings and Doubts are the ones that belong to no unit, such as at
	// an import. They are listed when the file is in scope. An analyzer
	// whose units never span files may put all of its own here, since every
	// unit of a file in scope is reported.
	Sightings []Sighting
	Doubts    []Doubt
	Warnings  []string
}

// Unit kinds that are not a declaration kind.
const (
	UnitKindOutsideTypes = "outside_types"
	UnitKindFile         = "file"
)

// OutsideTypesSuffix ends the name of the unit that holds the code outside
// types of a file.
const OutsideTypesSuffix = " (outside types)"

// OutsideTypesName is the name of the outside-types unit of the file at
// path.
func OutsideTypesName(path string) string {
	return path + OutsideTypesSuffix
}

// Unit is one measured unit, or a member fragment of one, before points
// and limits are applied.
type Unit struct {
	// Name is the type name, "<path> (outside types)", or "<path>" in file
	// mode.
	Name string
	// Kind is the declaration kind as the reader sees it (class, interface,
	// struct, ...), or UnitKindOutsideTypes, or UnitKindFile.
	Kind string
	// Line and Col locate the declaration, the first line of code outside
	// types, or 1:1 for a file unit.
	Line, Col int
	// Key identifies a type unit for member attachment; zero otherwise.
	Key UnitKey
	// AttachTo is set on a member fragment: the pipeline merges it into the
	// unit with this key.
	AttachTo    *UnitKey
	Occurrences []Occurrence
	// Sightings and Doubts are the ones of the unit's code. They are listed
	// only when the unit is reported, so a narrowed run lists what a full
	// run lists for the same units.
	Sightings []Sighting
	Doubts    []Doubt
}

// Occurrence is one counted construct. Positions are 1-based; EndLine and
// EndCol point just past the construct, like an editor range.
type Occurrence struct {
	Item config.ItemID
	// Path is the file of the occurrence; a unit can span files.
	Path            string
	Line, Col       int
	EndLine, EndCol int
	Count           int
	// Key, when not empty, makes the item a distinct-key item (coupling):
	// the pipeline counts distinct keys per unit and keeps the first
	// occurrence of each key.
	Key string
	// SupersededBy, when set, drops this occurrence if that item is
	// configured for the unit's file, whatever its applies_to.
	SupersededBy config.ItemID
}

// Sighting is one construct of the construct family table seen in the code,
// counted or not.
type Sighting struct {
	Construct config.ConstructID
	Path      string
	Line, Col int
}

// Doubt is a construct the analyzer could not classify for certain. The
// doubt itself is never counted: the construct counts as Counted, or as
// nothing when Counted is empty.
type Doubt struct {
	Construct config.ConstructID
	Question  string
	Path      string
	Line, Col int
	// Counted is the item the construct counts as now, if any. Instead is
	// the item it would count as if the answer were yes. A doubt that sets
	// Instead is listed only when the answer could change the ICP: Instead
	// is configured for the unit's file and its points for the unit's side
	// differ from those of Counted. A doubt without Instead is always
	// listed.
	Counted, Instead config.ItemID
}

package config

import (
	"slices"
	"time"
)

// SchemaVersion is the only value "version" may hold.
const SchemaVersion = 2

// PatternAll matches every file and must open every pattern list.
const PatternAll = ".*"

// Canonical item ids. Each one is a core item, or an optional cdd-lint item.
const (
	ItemConditionalBranch     ItemID = "conditional_branch"
	ItemSwitchCase            ItemID = "switch_case"
	ItemConditionalExpression ItemID = "conditional_expression"
	ItemLoop                  ItemID = "loop"
	ItemNestedLoop            ItemID = "nested_loop"
	ItemLogicalOperator       ItemID = "logical_operator"
	ItemOptionalChaining      ItemID = "optional_chaining"
	ItemExceptionHandling     ItemID = "exception_handling"
	ItemErrorCheck            ItemID = "error_check"
	ItemContextualCoupling    ItemID = "contextual_coupling"
	ItemFunctionArgument      ItemID = "function_argument"
	ItemInheritance           ItemID = "inheritance"
	ItemFrameworkCoupling     ItemID = "framework_coupling"
	ItemStdlibCoupling        ItemID = "stdlib_coupling"
	ItemLocalVariable         ItemID = "local_variable"
)

// Construct ids of the construct family table. Analyzers report a Sighting of
// every construct they see, counted or not, so the core can list the
// constructs that no configured item covers.
const (
	ConstructIf                   ConstructID = "if"
	ConstructElseIf               ConstructID = "else_if"
	ConstructElse                 ConstructID = "else"
	ConstructCaseGuard            ConstructID = "case_guard"
	ConstructCase                 ConstructID = "case"
	ConstructDefault              ConstructID = "default"
	ConstructTernary              ConstructID = "ternary"
	ConstructLoop                 ConstructID = "loop"
	ConstructNestedLoop           ConstructID = "nested_loop"
	ConstructHigherOrderIteration ConstructID = "higher_order_iteration"
	ConstructTry                  ConstructID = "try"
	ConstructCatch                ConstructID = "catch"
	ConstructFinally              ConstructID = "finally"
	ConstructThrow                ConstructID = "throw"
	ConstructPromiseCatch         ConstructID = "promise_catch"
	ConstructErrorCheck           ConstructID = "error_check"
	ConstructDefer                ConstructID = "defer"
	ConstructRecover              ConstructID = "recover"
	ConstructLogicalOperator      ConstructID = "logical_operator"
	ConstructLogicalAssignment    ConstructID = "logical_assignment"
	ConstructNullish              ConstructID = "nullish"
	ConstructOptionalChain        ConstructID = "optional_chain"
	ConstructElvis                ConstructID = "elvis"
	ConstructFunctionArgument     ConstructID = "function_argument"
	ConstructFunctionProp         ConstructID = "function_prop"
	ConstructDecorator            ConstructID = "decorator"
	ConstructProjectType          ConstructID = "project_type"
	ConstructProjectFunction      ConstructID = "project_function"
	ConstructExtendsClass         ConstructID = "extends_class"
	ConstructImplements           ConstructID = "implements"
	ConstructInterfaceExtends     ConstructID = "interface_extends"
	ConstructEmbedding            ConstructID = "embedding"
	ConstructAnonymousClass       ConstructID = "anonymous_class"
	ConstructUnresolvedImport     ConstructID = "unresolved_import"
)

// Sides of a unit, and the applies_to values of an item.
const (
	SideProduction Side = "production"
	SideTest       Side = "test"
	SideBoth       Side = "both"
)

// Unit modes of a language.
const (
	UnitType UnitMode = "type"
	UnitFile UnitMode = "file"
)

// Project types.
const (
	ProjectGreenfield = "greenfield"
	ProjectLegacy     = "legacy"
)

// Legacy modes.
const (
	ModeStrictAll       = "strict_all"
	ModeStrictOnNewOnly = "strict_on_new_only"
	ModeBoyScout        = "boy_scout"
	ModeMeasureOnly     = "measure_only"
)

// Reporter formats.
const (
	FormatConsole  = "console"
	FormatJSON     = "json"
	FormatXML      = "xml"
	FormatMarkdown = "markdown"
)

// RegexPrefix marks an include/exclude entry as a regular expression; every
// other entry is a glob.
const RegexPrefix = "regex:"

// GlobPrefix is the optional, default prefix of an include/exclude entry.
const GlobPrefix = "glob:"

// NestedConfigName is the file name of a configuration.
const NestedConfigName = "cdd.config.yaml"

var items = []ItemID{
	ItemConditionalBranch,
	ItemSwitchCase,
	ItemConditionalExpression,
	ItemLoop,
	ItemNestedLoop,
	ItemLogicalOperator,
	ItemOptionalChaining,
	ItemExceptionHandling,
	ItemErrorCheck,
	ItemContextualCoupling,
	ItemFunctionArgument,
	ItemInheritance,
	ItemFrameworkCoupling,
	ItemStdlibCoupling,
	ItemLocalVariable,
}

var sides = []Side{SideProduction, SideTest, SideBoth}

var unitModes = []UnitMode{UnitType, UnitFile}

var projectTypes = []string{ProjectGreenfield, ProjectLegacy}

type limitBand struct{ def, lo, hi int }

var limitBands = map[string]limitBand{
	ProjectGreenfield: {def: 7, lo: 7, hi: 14},
	ProjectLegacy:     {def: 25, lo: 20, hi: 40},
}

var legacyModes = []string{ModeStrictAll, ModeStrictOnNewOnly, ModeBoyScout, ModeMeasureOnly}

var reporterFormats = []string{FormatConsole, FormatJSON, FormatXML, FormatMarkdown}

// Items returns every item id in canonical order.
func Items() []ItemID {
	return slices.Clone(items)
}

// IsItem reports whether id is a known item id.
func IsItem(id ItemID) bool {
	return slices.Contains(items, id)
}

// Sides returns the allowed applies_to values.
func Sides() []Side {
	return slices.Clone(sides)
}

// IsSide reports whether s is a known applies_to value.
func IsSide(s Side) bool {
	return slices.Contains(sides, s)
}

// UnitModes returns the allowed units values.
func UnitModes() []UnitMode {
	return slices.Clone(unitModes)
}

// IsUnitMode reports whether m is a known unit mode.
func IsUnitMode(m UnitMode) bool {
	return slices.Contains(unitModes, m)
}

// ProjectTypes returns the allowed project_type values.
func ProjectTypes() []string {
	return slices.Clone(projectTypes)
}

// IsProjectType reports whether pt is a known project type.
func IsProjectType(pt string) bool {
	return slices.Contains(projectTypes, pt)
}

// DefaultLimit returns the ICP limit cdd init proposes for pt: 7 for
// greenfield, 25 for legacy. Unknown types get the greenfield value.
func DefaultLimit(pt string) int {
	return bandFor(pt).def
}

// LimitBand returns the inclusive limit range docs/cdd.md recommends for pt:
// 7-14 for greenfield, 20-40 for legacy. A limit outside the band is only a
// warning.
func LimitBand(pt string) (lo, hi int) {
	b := bandFor(pt)
	return b.lo, b.hi
}

func bandFor(pt string) limitBand {
	if b, ok := limitBands[pt]; ok {
		return b
	}
	return limitBands[ProjectGreenfield]
}

// LegacyModes returns the allowed legacy_mode values.
func LegacyModes() []string {
	return slices.Clone(legacyModes)
}

// IsLegacyMode reports whether mode is a known legacy mode.
func IsLegacyMode(mode string) bool {
	return slices.Contains(legacyModes, mode)
}

// ReporterFormats returns the allowed reporter.format values.
func ReporterFormats() []string {
	return slices.Clone(reporterFormats)
}

// IsReporterFormat reports whether f is a known reporter format.
func IsReporterFormat(f string) bool {
	return slices.Contains(reporterFormats, f)
}

// DefaultTimeout is the analysis budget written to a new file.
func DefaultTimeout() time.Duration {
	return 5 * time.Minute
}

// DefaultScanTimeout is the budget cdd init spends detecting languages and
// packages. It is not part of the schema.
func DefaultScanTimeout() time.Duration {
	return 4 * time.Second
}

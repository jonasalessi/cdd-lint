package typescript

import "github.com/jonasalessi/cdd-lint/internal/config"

// question is one kind of doubt: the construct, what it asks, and the item
// the construct would count as if the answer were yes. None of these
// constructs counts as anything now.
type question struct {
	construct config.ConstructID
	text      string
	instead   config.ItemID
}

// The doubts the analyzer raises.
var (
	// unresolvedImport is an internal import that no project file or
	// declaration answers.
	unresolvedImport = question{
		construct: config.ConstructUnresolvedImport,
		text:      "Which project file does this import name? cdd cannot resolve it.",
		instead:   config.ItemContextualCoupling,
	}
	// unprovenFunctionArgument is a name argument with a sign of a function
	// but no proof.
	unprovenFunctionArgument = question{
		construct: config.ConstructFunctionArgument,
		text:      "Is this argument a function? cdd sees a sign of one but no proof.",
		instead:   config.ItemFunctionArgument,
	}
	// logicalAssignment is `&&=` or `||=`.
	logicalAssignment = question{
		construct: config.ConstructLogicalAssignment,
		text:      "Is &&= or ||= a logical operator? No item says, so it is not counted.",
		instead:   config.ItemLogicalOperator,
	}
	// loopAcrossFunction is a loop in a function that a loop encloses.
	loopAcrossFunction = question{
		construct: config.ConstructNestedLoop,
		text:      "Is this loop nested? A loop encloses the function it runs in.",
		instead:   config.ItemNestedLoop,
	}
)

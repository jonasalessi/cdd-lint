package jvm

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// Nesting is where a loop sits relative to the loops around it.
type Nesting uint8

const (
	// NotNested is a loop no other loop of its function encloses.
	NotNested Nesting = iota
	// Nested is a loop another loop of the same function encloses.
	Nested
	// AcrossLambda is a loop in a lambda or anonymous function that another
	// loop encloses. Whether the lambda runs inside that loop takes more
	// than the syntax to tell.
	AcrossLambda
)

// Enclosed is the nesting of a loop another loop encloses, across a lambda
// or not.
func Enclosed(acrossLambda bool) Nesting {
	if acrossLambda {
		return AcrossLambda
	}
	return Nested
}

// acrossLambdaQuestion is the doubt a loop across a lambda raises.
const acrossLambdaQuestion = "a loop encloses the lambda this loop runs in; is it a nested loop?"

// CountNesting counts a nested loop at the keyword of a loop nested in its
// function, and doubts one nested across a lambda: it counts as nothing
// now, and as a nested loop if the lambda runs inside the outer loop.
func (r *Recorder) CountNesting(nesting Nesting, keyword *ts.Node) {
	switch nesting {
	case Nested:
		r.Count(config.ItemNestedLoop, config.ConstructNestedLoop, keyword)
	case AcrossLambda:
		r.Doubt(analyze.Doubt{
			Construct: config.ConstructNestedLoop, Question: acrossLambdaQuestion, Instead: config.ItemNestedLoop,
		}, keyword)
	}
}

package golang

import (
	"go/ast"
	"go/token"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// branches counts conditional_branch and switch_case. An `if` is one branch,
// each `else if` one more and the final `else` one more. An `if` with the
// error-check shape is an error_check, and its branch is superseded: the
// pipeline drops it when error_check is configured. Each `case` keyword and
// each `default` of a switch, a type switch and a select is one switch_case,
// however many values the case lists.
type branches struct {
	rec *recorder
}

// visit counts n when it is a branch.
func (b *branches) visit(n ast.Node, up ancestry) {
	switch n := n.(type) {
	case *ast.IfStmt:
		b.countIf(n, isElseIf(n, up.parent()))
	case *ast.CaseClause:
		b.countArm(n.Case, n.Colon, n.List == nil)
	case *ast.CommClause:
		b.countArm(n.Case, n.Colon, n.Comm == nil)
	}
}

// countIf counts the head of an `if` and its final `else` block. An `else
// if` is an IfStmt of its own, so it counts itself.
func (b *branches) countIf(n *ast.IfStmt, elseIf bool) {
	if elseIf {
		b.branch(n, config.ConstructElseIf)
	} else {
		b.countHead(n)
	}
	if block, ok := n.Else.(*ast.BlockStmt); ok {
		b.branch(block, config.ConstructElse)
	}
}

// countHead counts an `if` that is not an `else if`, by its shape.
func (b *branches) countHead(n *ast.IfStmt) {
	switch check := classifyErrorCheck(n); check.shape {
	case shapeErrorCheck:
		b.countErrorCheck(n)
	case shapeUnproven:
		b.rec.doubt(config.ConstructErrorCheck, unprovenErrorQuestion(check.subject), n.Pos())
		b.branch(n, config.ConstructIf)
	default:
		b.branch(n, config.ConstructIf)
	}
}

// countErrorCheck counts an error check and its superseded branch.
func (b *branches) countErrorCheck(n *ast.IfStmt) {
	b.rec.count(config.ItemErrorCheck, n)
	b.rec.sight(config.ConstructErrorCheck, n.Pos())
	superseded := b.rec.occurrence(config.ItemConditionalBranch, n.Pos(), n.End())
	superseded.SupersededBy = config.ItemErrorCheck
	b.rec.add(superseded)
}

// branch counts one conditional_branch over n.
func (b *branches) branch(n ast.Node, construct config.ConstructID) {
	b.rec.count(config.ItemConditionalBranch, n)
	b.rec.sight(construct, n.Pos())
}

// countArm counts one switch_case from the `case` or `default` keyword to
// its colon.
func (b *branches) countArm(keyword, colon token.Pos, isDefault bool) {
	b.rec.add(b.rec.occurrence(config.ItemSwitchCase, keyword, colon+1))
	if isDefault {
		b.rec.sight(config.ConstructDefault, keyword)
	} else {
		b.rec.sight(config.ConstructCase, keyword)
	}
}

// isElseIf reports whether n is the `else if` of the statement above it.
func isElseIf(n *ast.IfStmt, parent ast.Node) bool {
	outer, ok := parent.(*ast.IfStmt)
	return ok && outer.Else == n
}

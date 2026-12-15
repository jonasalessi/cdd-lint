package golang

import (
	"go/ast"
	"slices"
)

// nodeRule is one counting rule. It sees every node of a unit in pre-order,
// with the ancestors of the node, outermost first.
type nodeRule interface {
	visit(n ast.Node, up ancestry)
}

// ancestry is the chain of nodes above the node being visited.
type ancestry []ast.Node

// parent returns the node directly above. Only a statement asks for it, and
// a statement lies in the body of a function, so the ancestry is never empty.
func (a ancestry) parent() ast.Node {
	return a[len(a)-1]
}

// loopsAbove counts the loops above the node within the same function: a
// func literal starts a function of its own.
func (a ancestry) loopsAbove() int {
	loops := 0
	for _, n := range slices.Backward(a) {
		switch n.(type) {
		case *ast.FuncLit, *ast.FuncDecl:
			return loops
		case *ast.ForStmt, *ast.RangeStmt:
			loops++
		}
	}
	return loops
}

// loopAroundLiteral reports whether the node runs in a func literal that a
// loop of an enclosing function holds.
func (a ancestry) loopAroundLiteral() bool {
	inLiteral := false
	for _, n := range slices.Backward(a) {
		switch n.(type) {
		case *ast.FuncDecl:
			return false
		case *ast.FuncLit:
			inLiteral = true
		case *ast.ForStmt, *ast.RangeStmt:
			if inLiteral {
				return true
			}
		}
	}
	return false
}

// walker hands every node of a unit to each rule, keeping the ancestry.
type walker struct {
	rules []nodeRule
	stack ancestry
}

// walk visits the subtree of each node.
func (w *walker) walk(nodes []ast.Node) {
	for _, n := range nodes {
		ast.Inspect(n, w.visit)
	}
}

// visit is the ast.Inspect callback. It always descends, because a unit owns
// every construct nested inside it.
func (w *walker) visit(n ast.Node) bool {
	if n == nil {
		w.stack = w.stack[:len(w.stack)-1]
		return true
	}
	for _, r := range w.rules {
		r.visit(n, w.stack)
	}
	w.stack = append(w.stack, n)
	return true
}

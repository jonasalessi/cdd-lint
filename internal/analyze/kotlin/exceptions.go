package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// tryBlock counts a `try`, a statement or an expression, on its keyword.
func tryBlock(c *collector, n *ts.Node) {
	c.Count(config.ItemExceptionHandling, config.ConstructTry, n.Child(0))
}

// catchBlock counts one `catch` and binds its parameter.
func catchBlock(c *collector, n *ts.Node) {
	c.Count(config.ItemExceptionHandling, config.ConstructCatch, n.Child(0))
	if name := c.g.childOfKind(n, kindIdentifier); name != nil {
		c.Seg.Bound.Add(c.Text(name))
	}
}

// finallyBlock counts one `finally`.
func finallyBlock(c *collector, n *ts.Node) {
	c.Count(config.ItemExceptionHandling, config.ConstructFinally, n.Child(0))
}

// throwKeyword sights a `throw`, which hands the error on and never counts.
func throwKeyword(c *collector, n *ts.Node) {
	c.Sight(config.ConstructThrow, n.Child(0))
}

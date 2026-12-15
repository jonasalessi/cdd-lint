package java

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// tryBlock counts a `try`, with resources or not, on its keyword.
func tryBlock(c *collector, n *ts.Node) {
	c.Count(config.ItemExceptionHandling, config.ConstructTry, n.Child(0))
}

// catchBlock counts one `catch`; a multi-catch is one clause.
func catchBlock(c *collector, n *ts.Node) {
	c.Count(config.ItemExceptionHandling, config.ConstructCatch, n.Child(0))
}

// finallyBlock counts one `finally`.
func finallyBlock(c *collector, n *ts.Node) {
	c.Count(config.ItemExceptionHandling, config.ConstructFinally, n.Child(0))
}

// throwKeyword sights a `throw` statement or a `throws` clause, which hand
// the error on and never count.
func throwKeyword(c *collector, n *ts.Node) {
	c.Sight(config.ConstructThrow, n.Child(0))
}

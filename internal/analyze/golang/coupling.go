package golang

import (
	"go/ast"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// coupling counts the project types a unit names, keyed by "importpath.Type"
// so that the pipeline counts each type once. A name counts in any position,
// an embedded type included. The unit's own type does not count, and in file
// mode neither do the types of the file. A project function, const or var is
// only sighted; a package of the standard library or of a third party is
// keyed by its import path under the optional coupling items.
type coupling struct {
	rec     *recorder
	names   *names
	refs    *referenceFilter
	own     map[string]bool
	sighted map[string]bool
}

// newCoupling returns the coupling rule of one unit.
func newCoupling(rec *recorder, n *names, own map[string]bool) *coupling {
	return &coupling{rec: rec, names: n, refs: newReferenceFilter(), own: own, sighted: map[string]bool{}}
}

// visit resolves n when it names something.
func (c *coupling) visit(n ast.Node, _ ancestry) {
	c.refs.observe(n)
	switch n := n.(type) {
	case *ast.SelectorExpr:
		c.selector(n)
	case *ast.Ident:
		if c.refs.isReference(n) {
			c.record(c.names.ident(n), n)
		}
	}
}

// selector resolves `pkg.Name`. The qualifier of a resolved selector is a
// package, not a name of its own.
func (c *coupling) selector(sel *ast.SelectorExpr) {
	sym, ok := c.names.qualified(sel)
	if !ok {
		return
	}
	if qualifier, isIdent := sel.X.(*ast.Ident); isIdent {
		c.refs.skip(qualifier)
	}
	c.record(sym, sel)
}

// record counts or sights one resolved name.
func (c *coupling) record(sym symbol, n ast.Node) {
	switch sym.kind {
	case symType:
		c.projectType(sym.key, n)
	case symFunction, symConstant:
		c.sightOnce(config.ConstructProjectFunction, sym.key, n)
	case symStdlib:
		c.rec.countKeyed(config.ItemStdlibCoupling, sym.key, n)
	case symThirdParty:
		c.rec.countKeyed(config.ItemFrameworkCoupling, sym.key, n)
	}
}

// projectType counts a project type that is not the unit itself.
func (c *coupling) projectType(key string, n ast.Node) {
	if c.own[key] {
		return
	}
	c.rec.countKeyed(config.ItemContextualCoupling, key, n)
	c.sightOnce(config.ConstructProjectType, key, n)
}

// sightOnce records one sighting of construct per distinct name.
func (c *coupling) sightOnce(construct config.ConstructID, key string, n ast.Node) {
	if c.sighted[key] {
		return
	}
	c.sighted[key] = true
	c.rec.sight(construct, n.Pos())
}

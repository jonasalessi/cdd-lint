package golang

import (
	"cmp"
	"go/ast"
	"go/token"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// The Kind values of a Go type unit, as a reader sees the declaration; a
// fragment carries the methods of a type declared in another file.
const (
	unitStruct    = "struct"
	unitInterface = "interface"
	unitType      = "type"
	unitMethods   = "methods"
)

// outsideTypesSuffix ends the name of the unit that holds a file's code
// outside types.
const outsideTypesSuffix = " (outside types)"

// unitPlan is one unit before it is measured: the unit itself and the nodes
// whose subtrees its occurrences are counted over. own is the coupling key of
// the unit's own type, which the unit does not count.
type unitPlan struct {
	unit  analyze.Unit
	own   string
	nodes []ast.Node
}

// planner groups the top-level declarations of one file into type units,
// member fragments and the `(outside types)` unit.
type planner struct {
	src       *source
	path      string
	rc        analyze.ResolveContext
	declared  map[string]*unitPlan
	fragments map[string]*unitPlan
	outside   *unitPlan
	plans     []*unitPlan
}

// planUnits returns the units of a file in source order, per the unit mode.
func planUnits(src *source, path string, rc analyze.ResolveContext) []*unitPlan {
	if rc.Mode == config.UnitFile {
		return planFile(src, path)
	}
	p := &planner{src: src, path: path, rc: rc, declared: map[string]*unitPlan{}, fragments: map[string]*unitPlan{}}
	p.addTypes()
	for _, decl := range src.file.Decls {
		p.add(decl)
	}
	slices.SortStableFunc(p.plans, byPosition)
	return p.plans
}

// addTypes opens one unit per top-level type before any method is placed, so
// a method written above its type still joins it.
func (p *planner) addTypes() {
	for _, decl := range p.src.file.Decls {
		for _, spec := range typeSpecs(decl) {
			plan := p.typePlan(spec)
			p.declared[spec.Name.Name] = plan
			p.plans = append(p.plans, plan)
		}
	}
}

// add places one top-level declaration that is not a type.
func (p *planner) add(decl ast.Decl) {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		p.addFunc(d)
	case *ast.GenDecl:
		if d.Tok == token.VAR || d.Tok == token.CONST {
			p.addOutside(d)
		}
	}
}

// addFunc places a free function outside types and a method with its type.
func (p *planner) addFunc(fn *ast.FuncDecl) {
	if fn.Recv == nil {
		p.addOutside(fn)
		return
	}
	p.addMethod(fn, receiverName(fn))
}

// addMethod joins a method to the unit of its type in this file, to a
// fragment of its type declared in another file of the same side, or else
// to the `(outside types)` unit, where its type is coupling like any other.
func (p *planner) addMethod(fn *ast.FuncDecl, owner string) {
	if plan, ok := p.declared[owner]; ok {
		plan.nodes = append(plan.nodes, fn)
		return
	}
	if owner != "" && p.attachable(owner) {
		plan := p.fragment(owner, fn)
		plan.nodes = append(plan.nodes, fn)
		return
	}
	p.addOutside(fn)
}

// attachable reports whether owner is a type of the package declared in a
// file of the same side as this one.
func (p *planner) attachable(owner string) bool {
	side := p.rc.SideOf(p.path)
	for _, d := range p.rc.Table.Lookup(p.src.scope, owner) {
		if d.Kind == analyze.DeclType && p.rc.SideOf(d.File) == side {
			return true
		}
	}
	return false
}

// fragment returns the fragment of owner, opening it at fn on first sight.
func (p *planner) fragment(owner string, fn *ast.FuncDecl) *unitPlan {
	if plan, ok := p.fragments[owner]; ok {
		return plan
	}
	key := analyze.UnitKey{Scope: p.src.scope, Name: owner}
	plan := &unitPlan{unit: p.unitAt(owner, unitMethods, fn.Pos()), own: couplingKey(key)}
	plan.unit.Key, plan.unit.AttachTo = key, &key
	p.fragments[owner] = plan
	p.plans = append(p.plans, plan)
	return plan
}

// addOutside adds n to the `(outside types)` unit, opening it at n.
func (p *planner) addOutside(n ast.Node) {
	if p.outside == nil {
		p.outside = &unitPlan{unit: p.unitAt(p.path+outsideTypesSuffix, analyze.UnitKindOutsideTypes, n.Pos())}
		p.plans = append(p.plans, p.outside)
	}
	p.outside.nodes = append(p.outside.nodes, n)
}

// typePlan opens the unit of a top-level type at its name.
func (p *planner) typePlan(spec *ast.TypeSpec) *unitPlan {
	key := analyze.UnitKey{Scope: p.src.scope, Name: spec.Name.Name}
	plan := &unitPlan{unit: p.unitAt(spec.Name.Name, unitKind(spec.Type), spec.Pos()), own: couplingKey(key)}
	plan.unit.Key = key
	plan.nodes = []ast.Node{spec}
	return plan
}

// unitAt returns a unit named name of kind kind at pos.
func (p *planner) unitAt(name, kind string, pos token.Pos) analyze.Unit {
	at := p.src.fset.Position(pos)
	return analyze.Unit{Name: name, Kind: kind, Line: at.Line, Col: at.Column}
}

// planFile returns the one unit of a file in file mode: every top-level
// declaration but the imports. A file with nothing else has no unit.
func planFile(src *source, path string) []*unitPlan {
	plan := &unitPlan{unit: analyze.Unit{Name: path, Kind: analyze.UnitKindFile, Line: 1, Col: 1}}
	for _, decl := range src.file.Decls {
		if gen, ok := decl.(*ast.GenDecl); !ok || gen.Tok != token.IMPORT {
			plan.nodes = append(plan.nodes, decl)
		}
	}
	if len(plan.nodes) == 0 {
		return nil
	}
	return []*unitPlan{plan}
}

// typeSpecs returns the specs of a top-level `type` declaration, grouped or
// not, and nothing for every other declaration.
func typeSpecs(decl ast.Decl) []*ast.TypeSpec {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.TYPE {
		return nil
	}
	out := make([]*ast.TypeSpec, 0, len(gen.Specs))
	for _, spec := range gen.Specs {
		if ts, ok := spec.(*ast.TypeSpec); ok {
			out = append(out, ts)
		}
	}
	return out
}

// unitKind reports what a reader sees at a type declaration.
func unitKind(expr ast.Expr) string {
	switch expr.(type) {
	case *ast.StructType:
		return unitStruct
	case *ast.InterfaceType:
		return unitInterface
	default:
		return unitType
	}
}

// byPosition orders units by their position in the file.
func byPosition(a, b *unitPlan) int {
	return cmp.Or(cmp.Compare(a.unit.Line, b.unit.Line), cmp.Compare(a.unit.Col, b.unit.Col))
}

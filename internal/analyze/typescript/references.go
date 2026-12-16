package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// references records the mentions of module-level names in a statement
// and, once it is walked, keeps for Resolve those that no local declaration
// hides.
type references struct {
	g      *grammar
	src    []byte
	module *moduleScope
	scopes *localScopes
	place  *place
	// skip holds the ids of the name nodes that are not mentions.
	skip    map[uintptr]bool
	ledger  *ledger
	pending []pendingRef
}

// valueName records a mention of a module-level name in a value position,
// `new Order()` or `Plan.Gold`.
func (r *references) valueName(n *ts.Node) {
	r.mention(n, false)
}

// typeName records a mention of a module-level name in a type position.
func (r *references) typeName(n *ts.Node) {
	r.mention(n, true)
}

// mention records n when it names a module-level name and is not itself a
// declaration. Names that are neither imported nor declared at the top
// level are globals and never couple.
func (r *references) mention(n *ts.Node, typeSpace bool) {
	if r.skip[n.Id()] {
		return
	}
	name := treesitter.Text(n, r.src)
	if !r.module.has(name) {
		return
	}
	r.hold(nameRef{name: name, at: treesitter.SpanOf(n)}, typeSpace)
}

// nestedTypeName records `ns.Order` in a type position as a mention of
// Order through the import ns.
func (r *references) nestedTypeName(n *ts.Node) {
	name := field(n, r.g.fields.name)
	r.skip[name.Id()] = true
	r.qualified(n, field(n, r.g.fields.module), name)
}

// memberName records `ns.Order` in a value position as a mention of Order
// through the import ns.
func (r *references) memberName(n *ts.Node) {
	r.qualified(n, field(n, r.g.fields.object), field(n, r.g.fields.property))
}

// qualified records a mention of member through the import qualifier.
func (r *references) qualified(n, qualifier, member *ts.Node) {
	if ref, ok := r.namespaceMember(n, qualifier, member); ok {
		r.hold(ref, false)
	}
}

// namespaceMember is the mention at n of member through the import
// qualifier, which Resolve reads as a module when the import resolves to
// one: a namespace import, or a name re-exported by `export * as ns`. It
// reports false for any other qualifier, which is not a module.
func (r *references) namespaceMember(n, qualifier, member *ts.Node) (nameRef, bool) {
	if r.g.kindOf(qualifier) != kindIdentifier || member == nil {
		return nameRef{}, false
	}
	name := treesitter.Text(qualifier, r.src)
	if !r.module.isImported(name) {
		return nameRef{}, false
	}
	return nameRef{name: name, member: treesitter.Text(member, r.src), at: treesitter.SpanOf(n)}, true
}

// hold records a mention at the node being visited for settle.
func (r *references) hold(ref nameRef, typeSpace bool) {
	r.pending = append(r.pending, pendingRef{ref: ref, typeSpace: typeSpace, chain: r.place.here.chain})
}

// settle keeps every mention of the statement that no local declaration
// hides, and forgets them all.
func (r *references) settle() {
	view := r.scopes.sweep()
	for i := range r.pending {
		if !isLocal(view, &r.pending[i]) {
			r.ledger.keepRef(r.pending[i].ref)
		}
	}
	r.pending = nil
}

// isLocal reports whether a local declaration binds the mentioned name in
// its namespace. A qualified mention is hidden when its qualifier is.
func isLocal(view *scopeSweep, p *pendingRef) bool {
	if p.typeSpace && p.ref.member == "" {
		_, ok := view.localType(p.chain, p.ref.name)
		return ok
	}
	_, ok := view.value(p.chain, p.ref.name)
	return ok
}

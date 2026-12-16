package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// inheritance sights what classes and interfaces extend and implement, and
// records the parent of each class for the inheritance item: only a
// project class counts, which settle and Resolve decide.
type inheritance struct {
	g      *grammar
	src    []byte
	module *moduleScope
	// refs reads `ns.Base` through a namespace import.
	refs    *references
	scopes  *localScopes
	place   *place
	ledger  *ledger
	pending []pendingRef
}

// classExpression sights a class expression, which bills to the unit that
// holds it.
func (h *inheritance) classExpression(n *ts.Node) {
	h.ledger.sight(config.ConstructAnonymousClass, treesitter.SpanOf(keyword(n)))
}

// extendsClause sights the parent of a class and records it for the
// inheritance item.
func (h *inheritance) extendsClause(n *ts.Node) {
	for _, child := range treesitter.NamedChildrenInField(n, fieldValue) {
		parent := child
		h.ledger.sight(config.ConstructExtendsClass, treesitter.SpanOf(&parent))
		h.parent(&parent)
	}
}

// parent records `extends Base` and `extends ns.Base`. A call, as in a
// mixin, is not a class name and is not recorded.
func (h *inheritance) parent(parent *ts.Node) {
	switch h.g.kindOf(parent) {
	case kindIdentifier:
		h.hold(nameRef{name: treesitter.Text(parent, h.src), at: treesitter.SpanOf(parent)})
	case kindMemberExpression:
		object, property := field(parent, h.g.fields.object), field(parent, h.g.fields.property)
		if ref, ok := h.refs.namespaceMember(parent, object, property); ok {
			h.hold(ref)
		}
	}
}

// implementsClause sights each implemented interface.
func (h *inheritance) implementsClause(n *ts.Node) {
	for _, child := range treesitter.NamedChildren(n) {
		h.ledger.sight(config.ConstructImplements, treesitter.SpanOf(&child))
	}
}

// extendsTypeClause sights each interface an interface extends.
func (h *inheritance) extendsTypeClause(n *ts.Node) {
	for _, child := range treesitter.NamedChildrenInField(n, fieldType) {
		h.ledger.sight(config.ConstructInterfaceExtends, treesitter.SpanOf(&child))
	}
}

// hold records a parent named in the clause being visited for settle.
func (h *inheritance) hold(ref nameRef) {
	h.pending = append(h.pending, pendingRef{ref: ref, chain: h.place.here.chain})
}

// settle classifies every parent of the statement and forgets them all.
func (h *inheritance) settle() {
	view := h.scopes.sweep()
	for i := range h.pending {
		h.settleParent(view, &h.pending[i])
	}
	h.pending = nil
}

// settleParent counts the extends of a local class here, and leaves a
// module-level parent to Resolve.
func (h *inheritance) settleParent(view *scopeSweep, p *pendingRef) {
	if b, ok := view.value(p.chain, p.ref.name); ok {
		if b.kind == bindingType && p.ref.member == "" {
			h.ledger.occur(config.ItemInheritance, p.ref.at)
		}
		return
	}
	if h.module.has(p.ref.name) {
		h.ledger.keepParent(p.ref)
	}
}

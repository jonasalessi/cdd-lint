package typescript

import ts "github.com/tree-sitter/go-tree-sitter"

// pendingArguments holds the names passed as call arguments until the
// statement is walked. It then classifies a name bound inside the
// statement, and leaves a module-level one to Resolve. A global name says
// nothing.
type pendingArguments struct {
	module  *moduleScope
	scopes  *localScopes
	ledger  *ledger
	pending []pendingRef
}

// hold records the argument ref at n for settle; callback marks an
// argument of a known higher-order call.
func (a *pendingArguments) hold(ref nameRef, callback bool, n *ts.Node) {
	p := pendingAt(ref, n)
	p.callback = callback
	a.pending = append(a.pending, p)
}

// settle classifies every argument name of the statement and forgets them
// all.
func (a *pendingArguments) settle() {
	for i := range a.pending {
		a.settleArgument(&a.pending[i])
	}
	a.pending = nil
}

// settleArgument classifies a name argument bound inside the statement,
// and leaves a module-level one to Resolve.
func (a *pendingArguments) settleArgument(p *pendingRef) {
	if b, ok := a.scopes.value(p.chain, p.ref.name); ok {
		a.localArgument(p, b)
		return
	}
	if a.module.has(p.ref.name) {
		a.ledger.keepArgument(argRef{ref: p.ref, callback: p.callback})
		return
	}
	a.ledger.judge(p.ref.at, argumentVerdict(bindingUnknown, p.callback))
}

// localArgument classifies an argument bound inside the statement. A
// member of a local says nothing, and a local annotated with an imported
// type waits for Resolve to tell whether the type aliases a function.
func (a *pendingArguments) localArgument(p *pendingRef, b bindingInfo) {
	switch {
	case p.ref.member != "":
		a.ledger.judge(p.ref.at, argumentVerdict(bindingUnknown, p.callback))
	case b.kind == bindingNamed && a.module.has(b.typeName) && !a.module.isDeclared(b.typeName):
		a.ledger.keepArgument(argRef{ref: p.ref, callback: p.callback, typeName: b.typeName})
	default:
		a.ledger.judge(p.ref.at, argumentVerdict(a.namedKind(p.chain, b), p.callback))
	}
}

// namedKind resolves a bindingNamed through the local and same-file types:
// a function alias is a sign, any other type a value.
func (a *pendingArguments) namedKind(chain []uintptr, b bindingInfo) bindingKind {
	if b.kind != bindingNamed {
		return b.kind
	}
	if alias, ok := a.scopes.localType(chain, b.typeName); ok {
		return aliasKind(alias)
	}
	return aliasKind(a.module.declared[b.typeName].functionAlias)
}

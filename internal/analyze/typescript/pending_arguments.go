package typescript

// pendingArguments holds the names passed as call arguments until the
// statement is walked. It then classifies a name bound inside the
// statement, and leaves a module-level one to Resolve. A global name says
// nothing.
type pendingArguments struct {
	module  *moduleScope
	scopes  *localScopes
	place   *place
	ledger  *ledger
	pending []pendingRef
}

// hold records the argument ref of the call being visited for settle;
// callback marks an argument of a known higher-order call.
func (a *pendingArguments) hold(ref nameRef, callback bool) {
	a.pending = append(a.pending, pendingRef{ref: ref, callback: callback, chain: a.place.here.chain})
}

// settle classifies every argument name of the statement and forgets them
// all.
func (a *pendingArguments) settle() {
	view := a.scopes.sweep()
	for i := range a.pending {
		a.settleArgument(view, &a.pending[i])
	}
	a.pending = nil
}

// settleArgument classifies a name argument bound inside the statement,
// and leaves a module-level one to Resolve.
func (a *pendingArguments) settleArgument(view *scopeSweep, p *pendingRef) {
	if b, ok := view.value(p.chain, p.ref.name); ok {
		a.localArgument(view, p, b)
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
func (a *pendingArguments) localArgument(view *scopeSweep, p *pendingRef, b bindingInfo) {
	switch {
	case p.ref.member != "":
		a.ledger.judge(p.ref.at, argumentVerdict(bindingUnknown, p.callback))
	case b.kind == bindingNamed && a.module.has(b.typeName) && !a.module.isDeclared(b.typeName):
		a.ledger.keepArgument(argRef{ref: p.ref, callback: p.callback, typeName: b.typeName})
	default:
		a.ledger.judge(p.ref.at, argumentVerdict(a.namedKind(view, p.chain, b), p.callback))
	}
}

// namedKind resolves a bindingNamed through the local and same-file types:
// a function alias is a sign, any other type a value.
func (a *pendingArguments) namedKind(view *scopeSweep, chain *scopeLink, b bindingInfo) bindingKind {
	if b.kind != bindingNamed {
		return b.kind
	}
	if alias, ok := view.localType(chain, b.typeName); ok {
		return aliasKind(alias)
	}
	return aliasKind(a.module.declared[b.typeName].functionAlias)
}

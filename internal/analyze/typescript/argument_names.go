package typescript

// argumentResolver judges the module-level names passed as call
// arguments, and the locals annotated with an imported type.
type argumentResolver struct {
	names  *moduleNames
	ledger *ledger
}

// argument judges a module-level name passed as a call argument, or a
// local annotated with an imported type.
func (r *argumentResolver) argument(a argRef) {
	r.ledger.judge(a.ref.at, argumentVerdict(r.argumentKind(a), a.callback))
}

// argumentKind says what an argument holds.
func (r *argumentResolver) argumentKind(a argRef) bindingKind {
	if a.typeName != "" {
		return r.annotationKind(a.typeName)
	}
	if a.ref.member != "" {
		return r.memberKind(a.ref)
	}
	return r.symbolKind(r.names.lookup(a.ref.name))
}

// memberKind says what `q.member` holds: a member of a namespace import
// resolves in its module, an enum member is a value, and any other member
// gives no proof either way.
func (r *argumentResolver) memberKind(ref nameRef) bindingKind {
	qualifier := r.names.lookup(ref.name)
	switch {
	case qualifier.kind == symNamespace:
		return r.symbolKind(r.names.lookupRef(ref))
	case qualifier.kind == symType && qualifier.typeKind == unitEnum:
		return bindingValue
	default:
		return bindingUnknown
	}
}

// symbolKind says what a resolved name holds as an argument.
func (r *argumentResolver) symbolKind(s symbol) bindingKind {
	switch s.kind {
	case symFunction:
		return bindingFunction
	case symConstant:
		return r.constantKind(s.binding)
	case symType, symNamespace:
		return bindingValue
	default:
		return bindingUnknown
	}
}

// constantKind resolves the binding of a constant, whose annotation may
// name a type alias of a function type.
func (r *argumentResolver) constantKind(b bindingInfo) bindingKind {
	if b.kind == bindingNamed {
		return r.annotationKind(b.typeName)
	}
	return b.kind
}

// annotationKind is the kind of a name annotated with the type typeName.
func (r *argumentResolver) annotationKind(typeName string) bindingKind {
	s := r.names.lookup(typeName)
	return aliasKind(s.kind == symType && s.functionAlias)
}

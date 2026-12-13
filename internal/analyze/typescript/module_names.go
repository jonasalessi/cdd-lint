package typescript

// moduleNames resolves the module-level names of one file, a top-level
// declaration first, then an import, and memoizes each name.
type moduleNames struct {
	path    string
	module  *moduleScope
	exports *exportResolver
	symbols map[string]symbol
}

// lookup resolves a module-level name of the file.
func (n *moduleNames) lookup(name string) symbol {
	if s, ok := n.symbols[name]; ok {
		return s
	}
	s := n.resolveName(name)
	n.symbols[name] = s
	return s
}

// resolveName resolves a module-level name without the memo.
func (n *moduleNames) resolveName(name string) symbol {
	if d, ok := n.module.declared[name]; ok {
		return symbolOfTop(n.path, name, d)
	}
	if b, ok := n.module.imports[name]; ok {
		return n.exports.importSymbol(n.path, b)
	}
	return symbol{}
}

// lookupRef resolves a mention. A qualified mention through an import that
// resolves to a project module resolves its member in that module. Through
// a namespace import of any other module it is classified by its
// qualifier. Through any other import it names nothing: the qualifier is
// mentioned on its own.
func (n *moduleNames) lookupRef(ref nameRef) symbol {
	s := n.lookup(ref.name)
	switch {
	case ref.member == "":
		return s
	case s.kind == symNamespace:
		return n.exports.exported(s.scope, ref.member, 0)
	case n.module.isNamespace(ref.name):
		return s
	default:
		return symbol{}
	}
}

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

// lookupRef resolves a mention. A qualified mention through a namespace
// import resolves its member in that module; any other qualified mention
// is classified by its qualifier.
func (n *moduleNames) lookupRef(ref nameRef) symbol {
	s := n.lookup(ref.name)
	if ref.member == "" || s.kind != symNamespace {
		return s
	}
	return n.exports.exported(s.scope, ref.member, 0)
}

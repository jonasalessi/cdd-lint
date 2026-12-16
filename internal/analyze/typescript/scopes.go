package typescript

// localScopes holds the names declared inside one top-level statement, per
// scope node. TypeScript keeps values and types apart: a parameter called
// Order does not hide the type Order, but a type parameter does.
type localScopes struct {
	values map[uintptr]map[string]bindingInfo
	// types maps each local type to whether it aliases a function type.
	types map[uintptr]map[string]bool
}

// scopeLink is one node on the way from a mention up to the root of its
// statement. A chain of links lists the nodes whose scope a mention sees,
// innermost first.
type scopeLink struct {
	id uintptr
	up *scopeLink
}

// newLocalScopes returns empty scopes.
func newLocalScopes() *localScopes {
	return &localScopes{values: map[uintptr]map[string]bindingInfo{}, types: map[uintptr]map[string]bool{}}
}

// reset forgets every name, before the next statement.
func (s *localScopes) reset() {
	clear(s.values)
	clear(s.types)
}

// declareValue binds name as a value in scope.
func (s *localScopes) declareValue(scope uintptr, name string, b bindingInfo) {
	if s.values[scope] == nil {
		s.values[scope] = map[string]bindingInfo{}
	}
	s.values[scope][name] = b
}

// declareType binds name as a type in scope; functionAlias marks a type
// alias of a function type.
func (s *localScopes) declareType(scope uintptr, name string, functionAlias bool) {
	if s.types[scope] == nil {
		s.types[scope] = map[string]bool{}
	}
	s.types[scope][name] = functionAlias
}

// value returns the innermost value binding of name along chain, the
// nodes that enclose a mention, innermost first.
func (s *localScopes) value(chain *scopeLink, name string) (bindingInfo, bool) {
	for scope := chain; scope != nil; scope = scope.up {
		if b, ok := s.values[scope.id][name]; ok {
			return b, true
		}
	}
	return bindingInfo{}, false
}

// localType reports whether name is a local type along chain, and whether
// it aliases a function type.
func (s *localScopes) localType(chain *scopeLink, name string) (functionAlias, ok bool) {
	for scope := chain; scope != nil; scope = scope.up {
		if alias, found := s.types[scope.id][name]; found {
			return alias, true
		}
	}
	return false, false
}

package typescript

// localScopes holds the names declared inside one top-level statement, per
// scope node, and one link per node of the statement. TypeScript keeps
// values and types apart: a parameter called Order does not hide the type
// Order, but a type parameter does.
type localScopes struct {
	values map[uintptr]map[string]bindingInfo
	// types maps each local type to whether it aliases a function type.
	types map[uintptr]map[string]bool
	// links holds the link of every node walked, in walk order.
	links []*scopeLink
}

// scopeLink is one node of a statement. Followed upwards, links list the
// nodes whose scope a name mentioned inside the first one sees, innermost
// first.
type scopeLink struct {
	id uintptr
	up *scopeLink
	// order is the place of the node in walk order.
	order int
}

// newLocalScopes returns empty scopes.
func newLocalScopes() *localScopes {
	return &localScopes{values: map[uintptr]map[string]bindingInfo{}, types: map[uintptr]map[string]bool{}}
}

// reset forgets every name and every link, before the next statement.
func (s *localScopes) reset() {
	clear(s.values)
	clear(s.types)
	s.links = s.links[:0]
}

// link returns the link of the node id, the next one in walk order, whose
// parent has the link up.
func (s *localScopes) link(id uintptr, up *scopeLink) *scopeLink {
	l := &scopeLink{id: id, up: up, order: len(s.links)}
	s.links = append(s.links, l)
	return l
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

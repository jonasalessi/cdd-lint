package typescript

// scopeSweep looks the names of one settle pass up in constant time each.
// It replays the walk of the statement over its links and keeps, for every
// name, the bindings declared by the links it has entered and not yet
// left, innermost last. Lookups must come in the walk order of their
// chains, which is the order the walk held the mentions in.
type scopeSweep struct {
	scopes *localScopes
	// next is the walk order of the next link to enter.
	next int
	// path holds the links entered and not yet left, outermost first.
	path   []*scopeLink
	values map[string][]bindingInfo
	types  map[string][]bool
}

// sweep starts a sweep over the links of the statement.
func (s *localScopes) sweep() *scopeSweep {
	return &scopeSweep{scopes: s, values: map[string][]bindingInfo{}, types: map[string][]bool{}}
}

// value returns the innermost value binding of name seen from chain.
func (w *scopeSweep) value(chain *scopeLink, name string) (bindingInfo, bool) {
	w.moveTo(chain)
	return innermost(w.values[name])
}

// localType reports whether name is a local type seen from chain, and
// whether it aliases a function type.
func (w *scopeSweep) localType(chain *scopeLink, name string) (functionAlias, ok bool) {
	w.moveTo(chain)
	return innermost(w.types[name])
}

// moveTo enters every link up to chain in walk order, leaving on the way
// the links that do not enclose the one entered.
func (w *scopeSweep) moveTo(chain *scopeLink) {
	for ; w.next <= chain.order; w.next++ {
		w.enter(w.scopes.links[w.next])
	}
}

// enter leaves the links that do not enclose l, then pushes what l
// declares.
func (w *scopeSweep) enter(l *scopeLink) {
	for len(w.path) > 0 && w.path[len(w.path)-1] != l.up {
		w.leave()
	}
	w.path = append(w.path, l)
	for name, b := range w.scopes.values[l.id] {
		w.values[name] = append(w.values[name], b)
	}
	for name, alias := range w.scopes.types[l.id] {
		w.types[name] = append(w.types[name], alias)
	}
}

// leave pops what the innermost link entered declares.
func (w *scopeSweep) leave() {
	l := w.path[len(w.path)-1]
	w.path = w.path[:len(w.path)-1]
	for name := range w.scopes.values[l.id] {
		w.values[name] = w.values[name][:len(w.values[name])-1]
	}
	for name := range w.scopes.types[l.id] {
		w.types[name] = w.types[name][:len(w.types[name])-1]
	}
}

// innermost returns the last binding of stack, false when it is empty.
func innermost[T any](stack []T) (T, bool) {
	if len(stack) == 0 {
		var none T
		return none, false
	}
	return stack[len(stack)-1], true
}

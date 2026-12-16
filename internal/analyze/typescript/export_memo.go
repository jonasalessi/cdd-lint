package typescript

import "context"

// maxExportSteps caps the exported names one Resolve looks up, counting the
// lookups a remembered result answers.
const maxExportSteps = 100_000

// exportKey is one name a module exports.
type exportKey struct {
	scope, name string
}

// exportMemo remembers what each exported name resolved to, so a module
// many barrels lead to is looked up once. A name met again while it is
// being resolved is a cycle of re-exports and resolves to nothing.
//
// A result a cycle, the step cap or the end of the run cut short holds only
// for the lookup in progress; it is forgotten when that lookup ends.
type exportMemo struct {
	ctx      context.Context
	complete map[exportKey]symbol
	partial  map[exportKey]symbol
	active   map[exportKey]bool
	cuts     int
	steps    int
	maxSteps int
}

// newExportMemo returns an empty memo that looks up at most maxSteps names,
// and none once ctx ends.
func newExportMemo(ctx context.Context, maxSteps int) *exportMemo {
	return &exportMemo{
		ctx:      ctx,
		complete: map[exportKey]symbol{},
		partial:  map[exportKey]symbol{},
		active:   map[exportKey]bool{},
		maxSteps: maxSteps,
	}
}

// resolve returns what k resolves to, calling compute only when k is not
// known yet. It spends a step either way.
func (m *exportMemo) resolve(k exportKey, compute func() symbol) symbol {
	if !m.take() {
		return symbol{kind: symUnresolved}
	}
	if s, ok := m.known(k); ok {
		return s
	}
	cuts := m.cuts
	m.active[k] = true
	s := compute()
	delete(m.active, k)
	m.remember(k, s, cuts == m.cuts)
	return s
}

// take spends a step on one lookup. It reports false, and cuts the lookup
// in progress short, when no step is left or the context ended.
func (m *exportMemo) take() bool {
	if m.steps >= m.maxSteps || m.ctx.Err() != nil {
		m.cuts++
		return false
	}
	m.steps++
	return true
}

// charge spends a step on a lookup that found s without the memo, and
// returns s, or nothing when no step is left.
func (m *exportMemo) charge(s symbol) symbol {
	if !m.take() {
		return symbol{kind: symUnresolved}
	}
	return s
}

// known returns the remembered result of k, or nothing when k is in
// progress.
func (m *exportMemo) known(k exportKey) (symbol, bool) {
	if s, ok := m.complete[k]; ok {
		return s, true
	}
	if s, ok := m.partial[k]; ok {
		return s, true
	}
	if m.active[k] {
		m.cuts++
		return symbol{kind: symUnresolved}, true
	}
	return symbol{}, false
}

// remember stores the result of k: for good when nothing cut it short,
// otherwise until the outermost lookup ends.
func (m *exportMemo) remember(k exportKey, s symbol, whole bool) {
	if whole {
		m.complete[k] = s
	} else {
		m.partial[k] = s
	}
	if len(m.active) == 0 {
		clear(m.partial)
	}
}

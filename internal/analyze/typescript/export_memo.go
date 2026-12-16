package typescript

import "context"

// maxExportSteps caps the names one Resolve looks up through re-exports.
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
// known yet.
func (m *exportMemo) resolve(k exportKey, compute func() symbol) symbol {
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

// known returns the remembered result of k, or nothing when k is in
// progress or no step is left. Otherwise it spends a step on k.
func (m *exportMemo) known(k exportKey) (symbol, bool) {
	if s, ok := m.complete[k]; ok {
		return s, true
	}
	if s, ok := m.partial[k]; ok {
		return s, true
	}
	if m.active[k] || m.spent() {
		m.cuts++
		return symbol{kind: symUnresolved}, true
	}
	m.steps++
	return symbol{}, false
}

// spent reports whether the memo may look up no more names: its steps are
// used up or its context ended.
func (m *exportMemo) spent() bool {
	return m.steps >= m.maxSteps || m.ctx.Err() != nil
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

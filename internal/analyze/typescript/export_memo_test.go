package typescript

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExportMemoComputesANameOnce(t *testing.T) {
	m := newExportMemo(t.Context(), 10)
	calls := 0
	compute := func() symbol { calls++; return symbol{kind: symType} }
	k := exportKey{scope: "src/a.ts", name: "Order"}
	m.resolve(k, compute)
	assert.Equal(t, symType, m.resolve(k, compute).kind)
	assert.Equal(t, 1, calls)
}

func TestExportMemoEndsACycleUnresolved(t *testing.T) {
	m := newExportMemo(t.Context(), 10)
	k := exportKey{scope: "src/a.ts", name: "Order"}
	var inner symbol
	m.resolve(k, func() symbol { inner = m.resolve(k, nil); return symbol{} })
	assert.Equal(t, symUnresolved, inner.kind)
}

func TestExportMemoForgetsWhatACycleCutShortOnceTheLookupEnds(t *testing.T) {
	m := newExportMemo(t.Context(), 10)
	a, b := exportKey{scope: "src/a.ts", name: "Order"}, exportKey{scope: "src/b.ts", name: "Order"}
	m.resolve(a, func() symbol { return m.resolve(b, func() symbol { return m.resolve(a, nil) }) })
	assert.Equal(t, symType, m.resolve(b, func() symbol { return symbol{kind: symType} }).kind)
}

func TestExportMemoStopsLookingUpOnceTheStepsAreSpent(t *testing.T) {
	m := newExportMemo(t.Context(), 1)
	m.resolve(exportKey{scope: "src/a.ts", name: "Order"}, func() symbol { return symbol{kind: symType} })
	s := m.resolve(exportKey{scope: "src/b.ts", name: "Order"}, func() symbol { return symbol{kind: symType} })
	assert.Equal(t, symUnresolved, s.kind)
}

func TestExportMemoSpendsAStepOnARememberedName(t *testing.T) {
	m := newExportMemo(t.Context(), 2)
	k := exportKey{scope: "src/a.ts", name: "Order"}
	compute := func() symbol { return symbol{kind: symType} }
	m.resolve(k, compute)
	assert.Equal(t, symType, m.resolve(k, compute).kind)
	assert.Equal(t, symUnresolved, m.resolve(k, compute).kind)
}

func TestExportMemoForgetsWhatTheStepCapCutShortOnARememberedName(t *testing.T) {
	m := newExportMemo(t.Context(), 2)
	a, b := exportKey{scope: "src/a.ts", name: "Order"}, exportKey{scope: "src/b.ts", name: "Order"}
	m.resolve(a, func() symbol {
		m.resolve(b, func() symbol { return symbol{kind: symType} })
		return m.resolve(b, nil)
	})
	assert.Contains(t, m.complete, b, "b resolved before the cap")
	assert.NotContains(t, m.complete, a, "a was cut short")
}

func TestExportMemoStopsLookingUpOnceItsContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	m := newExportMemo(ctx, 10)
	s := m.resolve(exportKey{scope: "src/a.ts", name: "Order"}, func() symbol {
		t.Fatal("a memo whose context ended looks nothing up")
		return symbol{}
	})
	assert.Equal(t, symUnresolved, s.kind)
}

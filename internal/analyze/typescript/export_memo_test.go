package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExportMemoComputesANameOnce(t *testing.T) {
	m := newExportMemo(10)
	calls := 0
	compute := func() symbol { calls++; return symbol{kind: symType} }
	k := exportKey{scope: "src/a.ts", name: "Order"}
	m.resolve(k, compute)
	assert.Equal(t, symType, m.resolve(k, compute).kind)
	assert.Equal(t, 1, calls)
}

func TestExportMemoEndsACycleUnresolved(t *testing.T) {
	m := newExportMemo(10)
	k := exportKey{scope: "src/a.ts", name: "Order"}
	var inner symbol
	m.resolve(k, func() symbol { inner = m.resolve(k, nil); return symbol{} })
	assert.Equal(t, symUnresolved, inner.kind)
}

func TestExportMemoForgetsWhatACycleCutShortOnceTheLookupEnds(t *testing.T) {
	m := newExportMemo(10)
	a, b := exportKey{scope: "src/a.ts", name: "Order"}, exportKey{scope: "src/b.ts", name: "Order"}
	m.resolve(a, func() symbol { return m.resolve(b, func() symbol { return m.resolve(a, nil) }) })
	assert.Equal(t, symType, m.resolve(b, func() symbol { return symbol{kind: symType} }).kind)
}

func TestExportMemoStopsLookingUpOnceTheStepsAreSpent(t *testing.T) {
	m := newExportMemo(1)
	m.resolve(exportKey{scope: "src/a.ts", name: "Order"}, func() symbol { return symbol{kind: symType} })
	s := m.resolve(exportKey{scope: "src/b.ts", name: "Order"}, func() symbol { return symbol{kind: symType} })
	assert.Equal(t, symUnresolved, s.kind)
}

package treesitter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// TestSortOccurrences orders by line then column and keeps the order of
// two occurrences that start at the same place.
func TestSortOccurrences(t *testing.T) {
	occ := []analyze.Occurrence{
		{Item: "c", Line: 3, Col: 5},
		{Item: "a", Line: 1, Col: 9},
		{Item: "b", Line: 3, Col: 5},
		{Item: "d", Line: 3, Col: 1},
	}
	SortOccurrences(occ)
	var order []string
	for _, o := range occ {
		order = append(order, string(o.Item))
	}
	require.Equal(t, []string{"a", "d", "c", "b"}, order)
}

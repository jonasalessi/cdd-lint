package java

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// widthBudget is how long collecting one file with a very wide child list
// may take. Reading the children by index takes several times as long, and
// reading them with a cursor a small fraction of it, even under -race.
const widthBudget = 5 * time.Second

// manyComments is enough sibling comments to tell a linear read of a child
// list from a quadratic one.
var manyComments = strings.Repeat("/* c */\n", 40000)

func TestWideChildListsAreReadInLinearTime(t *testing.T) {
	sources := map[string]string{
		"comments before else":  "class Sample { void f(boolean x) { if (x) { }\n" + manyComments + "else { } } }\n",
		"top-level comments":    manyComments + "class Sample { }\n",
		"class body comments":   "class Sample {\n" + manyComments + "}\n",
		"comments before error": manyComments + "class {\n",
	}
	for name, src := range sources {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), widthBudget)
			defer cancel()
			in := analyze.CollectInput{Path: inlinePath, Src: []byte(src), Full: true}
			_, err := newTestAnalyzer(t).Collect(ctx, in)
			require.NoError(t, err)
			require.NoError(t, ctx.Err(), "collected within the budget")
		})
	}
}

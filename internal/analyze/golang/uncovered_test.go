package golang

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// sightedSource holds a construct of each family the Go items cover.
const sightedSource = `type Base struct{}

type T struct{ Base }

func (T) Run(xs []int, err error) error {
	defer recover()
	for range xs {
		for range xs {
		}
	}
	if err != nil {
		return err
	}
	switch len(xs) {
	case 0:
	default:
	}
	return nil
}
`

func TestOnlyRecoverIsUncoveredWithTheDefaultItems(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(sightedSource)}, withDefaultItems)

	require.Len(t, res.Uncovered, 1)
	assert.Equal(t, config.ConstructRecover, res.Uncovered[0].Construct)
	assert.Equal(t, 1, res.Uncovered[0].Count)
}

func TestDeferIsUncoveredWithoutFunctionArgument(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(sightedSource)}, withoutItem(config.ItemFunctionArgument))

	entry, ok := uncovered(res, config.ConstructDefer)
	require.True(t, ok)
	assert.Equal(t, 1, entry.Count, "the defer, not the recover call")
}

func TestShadowedRecoverIsNotSighted(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg("func f() {\n\trecover := func() {}\n\trecover()\n}\n")})

	_, ok := uncovered(res, config.ConstructRecover)
	assert.False(t, ok)
}

func TestEmbeddingIsUncoveredWithoutContextualCoupling(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(sightedSource)}, withoutItem(config.ItemContextualCoupling))

	_, ok := uncovered(res, config.ConstructEmbedding)
	assert.True(t, ok)
}

// withDefaultItems configures the items cdd init writes for Go.
func withDefaultItems(cfg *config.Config) {
	cfg.Items[Spec().ID][0].Items = Spec().Defaults.Items
}

func TestTypeTermsOfAConstraintAreNoEmbedding(t *testing.T) {
	res := runGo(t, map[string]string{
		"app/a.go": pkg("type Number interface{ int | float64 }\n\ntype Text interface{ ~string }\n"),
	}, withoutItem(config.ItemContextualCoupling))

	_, ok := uncovered(res, config.ConstructEmbedding)
	assert.False(t, ok)
}

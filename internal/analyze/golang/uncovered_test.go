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

func TestNoUncoveredConstructWithTheDefaultItems(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(sightedSource)}, withDefaultItems)

	assert.Empty(t, res.Uncovered)
}

func TestDeferIsUncoveredWithoutFunctionArgument(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(sightedSource)}, withoutItem(config.ItemFunctionArgument))

	entry, ok := uncovered(res, config.ConstructDeferRecover)
	require.True(t, ok)
	assert.Equal(t, 2, entry.Count, "the defer and the recover call")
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

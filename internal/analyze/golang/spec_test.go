package golang

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/regularfile"
)

func TestDefaultsAreTheGoTemplate(t *testing.T) {
	d := Spec().Defaults

	assert.Equal(t, config.UnitType, d.Unit)
	assert.Equal(t, 7, d.Limit)
	assert.Equal(t, 10, d.TestLimit)
	assert.Equal(t, []string{"**/*_test.go"}, d.Tests)
	assert.Equal(t, []string{"**/vendor/**", "**/*.pb.go", "**/*_gen.go"}, d.Exclude)
	one := config.ItemSetting{Points: 1, AppliesTo: config.SideBoth}
	assert.Equal(t, map[config.ItemID]config.ItemSetting{
		config.ItemConditionalBranch:  one,
		config.ItemErrorCheck:         one,
		config.ItemSwitchCase:         one,
		config.ItemLoop:               one,
		config.ItemLogicalOperator:    one,
		config.ItemContextualCoupling: one,
		config.ItemFunctionArgument:   one,
	}, d.Items)
}

func TestEveryItemHasADescriptionAndNoForeignItem(t *testing.T) {
	s := Spec()

	for _, id := range s.Items {
		assert.NotEmpty(t, s.Description(id), "item %q", id)
	}
	for _, absent := range []config.ItemID{
		config.ItemExceptionHandling, config.ItemInheritance,
		config.ItemConditionalExpression, config.ItemOptionalChaining,
	} {
		assert.False(t, s.Supports(absent), "item %q", absent)
	}
}

func TestDefaultItemsCoverTheGoConstructs(t *testing.T) {
	s := Spec()
	var configured []config.ItemID
	for id := range s.Defaults.Items {
		configured = append(configured, id)
	}

	covered := s.Covered(configured)
	for _, c := range []config.ConstructID{
		config.ConstructIf, config.ConstructElseIf, config.ConstructElse, config.ConstructErrorCheck,
		config.ConstructCase, config.ConstructDefault, config.ConstructLoop, config.ConstructNestedLoop,
		config.ConstructLogicalOperator, config.ConstructProjectType, config.ConstructProjectFunction,
		config.ConstructEmbedding, config.ConstructFunctionArgument, config.ConstructDefer,
	} {
		assert.True(t, covered[c], "construct %q", c)
	}
	assert.False(t, covered[config.ConstructRecover], "no Go item names recover")
}

func TestDetectPackagesReadsTheModuleLine(t *testing.T) {
	root := writeProject(t, map[string]string{})

	got, err := detectPackages(t.Context(), root)

	require.NoError(t, err)
	assert.Equal(t, []string{testModule}, got)
}

func TestDetectPackagesPassesOverGoModThatIsNotARegularFile(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, goModFile), 0o755))

	got, err := detectPackages(t.Context(), root)

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestDetectPackagesPassesOverGoModOverTheSizeCap(t *testing.T) {
	root := t.TempDir()
	modPath := filepath.Join(root, goModFile)
	require.NoError(t, os.WriteFile(modPath, []byte("module "+testModule+"\n"), 0o600))
	require.NoError(t, os.Truncate(modPath, regularfile.MaxSize+1))

	got, err := detectPackages(t.Context(), root)

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestDetectPackagesWithoutGoModFindsNothing(t *testing.T) {
	got, err := detectPackages(t.Context(), t.TempDir())

	require.NoError(t, err)
	assert.Empty(t, got)
}

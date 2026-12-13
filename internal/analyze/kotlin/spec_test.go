package kotlin

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// TestSpecDefaultsAreTheJavaDefaults pins what cdd init writes for Kotlin:
// the items, limits and test globs of Java, with optional chaining at 0
// points because Kotlin has `?.` and `?:` where Java has none.
func TestSpecDefaultsAreTheJavaDefaults(t *testing.T) {
	d := Spec().Defaults
	assert.Equal(t, config.UnitType, d.Unit)
	assert.Equal(t, 7, d.Limit)
	assert.Equal(t, 10, d.TestLimit)
	assert.Equal(t, []string{"**/src/test/**"}, d.Tests)
	assert.Equal(t, []string{"**/build/**", "**/target/**"}, d.Exclude)
	want := map[config.ItemID]config.ItemSetting{
		config.ItemOptionalChaining: {Points: 0, AppliesTo: config.SideBoth},
	}
	for _, id := range []config.ItemID{
		config.ItemConditionalBranch, config.ItemSwitchCase, config.ItemLoop, config.ItemNestedLoop,
		config.ItemExceptionHandling, config.ItemLogicalOperator, config.ItemContextualCoupling,
		config.ItemFunctionArgument, config.ItemInheritance,
	} {
		want[id] = config.ItemSetting{Points: 1, AppliesTo: config.SideBoth}
	}
	assert.Equal(t, want, d.Items)
}

// TestSpecDescribesAndCoversOnlyItsItems: every item has a rule line,
// Covers names no item the language does not support, and Kotlin has no
// ternary.
func TestSpecDescribesAndCoversOnlyItsItems(t *testing.T) {
	s := Spec()
	assert.NotContains(t, s.Items, config.ItemConditionalExpression)
	assert.NotContains(t, s.Items, config.ItemErrorCheck)
	for _, id := range s.Items {
		assert.NotEmpty(t, s.Description(id), id)
	}
	for id := range s.Covers {
		assert.True(t, s.Supports(id), id)
	}
	assert.True(t, s.Covered([]config.ItemID{config.ItemOptionalChaining})[config.ConstructElvis])
}

// TestSpecIsSafeToMutate: Spec hands out copies.
func TestSpecIsSafeToMutate(t *testing.T) {
	first := Spec()
	first.Extensions[0] = ".java"
	first.Covers[config.ItemLoop][0] = config.ConstructIf

	second := Spec()
	assert.Equal(t, []string{".kt"}, second.Extensions)
	assert.Equal(t, config.ConstructLoop, second.Covers[config.ItemLoop][0])
}

// TestDetectPackagesSkipsJavaFiles: the java source under com.acme.other
// is not read, and the build script never declared a package.
func TestDetectPackagesSkipsJavaFiles(t *testing.T) {
	got, err := Spec().DetectPackages(t.Context(), filepath.Join("testdata", "project"))
	require.NoError(t, err)
	assert.Equal(t, []string{"com.acme.billing", "com.acme.shared"}, got)
}

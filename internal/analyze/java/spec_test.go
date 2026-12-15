package java

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// TestSpecDefaultsAreTheJavaTemplate pins what cdd init writes for Java.
func TestSpecDefaultsAreTheJavaTemplate(t *testing.T) {
	d := Spec().Defaults
	assert.Equal(t, config.UnitType, d.Unit)
	assert.Equal(t, 7, d.Limit)
	assert.Equal(t, 10, d.TestLimit)
	assert.Equal(t, []string{"**/src/test/**"}, d.Tests)
	assert.Equal(t, []string{"**/src/main/java/**/config/**", "**/src/main/java/**/dto/**",
		"**/generated/**", "**/build/**", "**/target/**"}, d.Exclude)
	want := map[config.ItemID]config.ItemSetting{}
	for _, id := range []config.ItemID{
		config.ItemConditionalBranch, config.ItemSwitchCase, config.ItemConditionalExpression,
		config.ItemLoop, config.ItemNestedLoop, config.ItemExceptionHandling, config.ItemLogicalOperator,
		config.ItemContextualCoupling, config.ItemFunctionArgument, config.ItemInheritance,
	} {
		want[id] = config.ItemSetting{Points: 1, AppliesTo: config.SideBoth}
	}
	assert.Equal(t, want, d.Items)
}

// TestSpecDescribesAndCoversOnlyItsItems: every item has a rule line, and
// Covers names no item the language does not support.
func TestSpecDescribesAndCoversOnlyItsItems(t *testing.T) {
	s := Spec()
	assert.NotContains(t, s.Items, config.ItemOptionalChaining)
	assert.NotContains(t, s.Items, config.ItemErrorCheck)
	for _, id := range s.Items {
		assert.NotEmpty(t, s.Description(id), id)
	}
	for id := range s.Covers {
		assert.True(t, s.Supports(id), id)
	}
	assert.True(t, s.Covered([]config.ItemID{config.ItemLoop})[config.ConstructHigherOrderIteration])
}

// TestSpecIsSafeToMutate: Spec hands out copies.
func TestSpecIsSafeToMutate(t *testing.T) {
	first := Spec()
	first.Extensions[0] = ".kt"
	first.Covers[config.ItemLoop][0] = config.ConstructIf
	first.Defaults.Items[config.ItemLoop] = config.ItemSetting{Points: 9}

	second := Spec()
	assert.Equal(t, []string{".java"}, second.Extensions)
	assert.Equal(t, config.ConstructLoop, second.Covers[config.ItemLoop][0])
	assert.Equal(t, 1, second.Defaults.Items[config.ItemLoop].Points)
}

// TestDetectPackagesSkipsKotlinFiles: the kotlin source under
// com.acme.other is not read.
func TestDetectPackagesSkipsKotlinFiles(t *testing.T) {
	got, err := Spec().DetectPackages(t.Context(), filepath.Join("testdata", "project"))
	require.NoError(t, err)
	assert.Equal(t, []string{"com.acme.billing", "com.acme.shared"}, got)
}

// TestDetectPackagesSkipsKotlinOnlyProject: a project holding only a .kt
// file declares no Java package.
func TestDetectPackagesSkipsKotlinOnlyProject(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Main.kt"), []byte("package a.b\n"), 0o644))
	got, err := Spec().DetectPackages(t.Context(), dir)
	require.NoError(t, err)
	assert.Empty(t, got)
}

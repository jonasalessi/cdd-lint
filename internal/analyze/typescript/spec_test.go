package typescript

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestSpecSupportsEveryItemButErrorCheck(t *testing.T) {
	spec := Spec()
	for _, id := range config.Items() {
		assert.Equal(t, id != config.ItemErrorCheck, spec.Supports(id), id)
	}
	for _, id := range spec.Items {
		assert.NotEmpty(t, spec.Description(id), id)
	}
}

func TestSpecDefaultsAreTheTypeScriptTemplate(t *testing.T) {
	d := Spec().Defaults
	assert.Equal(t, config.UnitFile, d.Unit)
	assert.Equal(t, 7, d.Limit)
	assert.Equal(t, 10, d.TestLimit)
	assert.Equal(
		t,
		[]string{
			"**/*.test.ts", "**/*.test.tsx", "**/*.spec.ts", "**/*.spec.tsx",
			"**/*.test.mts", "**/*.spec.mts", "**/*.test.cts", "**/*.spec.cts",
			"**/__tests__/**",
		},
		d.Tests,
	)
	assert.Equal(t, []string{
		"**/node_modules/**", "**/dist/**", "**/*.d.ts", "**/*.d.mts", "**/*.d.cts", "**/generated/**",
	}, d.Exclude)
	assert.Len(t, d.Items, 10)
	assert.Equal(t, config.ItemSetting{Points: 0, AppliesTo: config.SideBoth}, d.Items[config.ItemOptionalChaining])
	assert.Equal(
		t,
		config.ItemSetting{Points: 1, AppliesTo: config.SideProduction},
		d.Items[config.ItemFunctionArgument],
	)
}

func TestSpecCoversTheExcludedConstructs(t *testing.T) {
	covered := Spec().Covered([]config.ItemID{config.ItemExceptionHandling, config.ItemLoop})
	for _, c := range []config.ConstructID{config.ConstructThrow, config.ConstructPromiseCatch, config.ConstructHigherOrderIteration} {
		assert.True(t, covered[c], c)
	}
	assert.False(t, Spec().Covered(config.Items())[config.ConstructDecorator], "no item mentions decorators")
}

func TestSpecLoopCoversNestedLoopsAndFunctionArgumentCoversPromiseCatch(t *testing.T) {
	spec := Spec()
	assert.True(t, spec.Covered([]config.ItemID{config.ItemLoop})[config.ConstructNestedLoop])
	assert.Contains(t, spec.Description(config.ItemLoop), "nested loops included")
	assert.True(t, spec.Covered([]config.ItemID{config.ItemFunctionArgument})[config.ConstructPromiseCatch])
}

func TestSpecLogicalOperatorDescribesAndCoversLogicalAssignment(t *testing.T) { // TC-L6
	spec := Spec()
	assert.Equal(t, "each &&, ||, &&= and ||=; not !, ?? or ?.", spec.Description(config.ItemLogicalOperator))
	assert.True(t, spec.Covered([]config.ItemID{config.ItemLogicalOperator})[config.ConstructLogicalAssignment])
}

func TestSpecExtensionsAreACopy(t *testing.T) {
	spec := Spec()
	spec.Extensions[0] = ".js"
	assert.Equal(t, []string{".ts", ".tsx", ".mts", ".cts"}, Spec().Extensions)
}

func TestDetectPackagesReadsTSConfigWithComments(t *testing.T) {
	got, err := Spec().DetectPackages(t.Context(), filepath.Join("testdata", "aliases"))
	require.NoError(t, err)
	assert.Equal(t, []string{"@app/", "@lib/"}, got)
}

func TestDetectPackagesOfABrokenTSConfig(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tsconfig.json"), []byte("{not json"), 0o644))
	got, err := Spec().DetectPackages(t.Context(), dir)
	require.NoError(t, err, "a tsconfig that does not parse is not an error")
	assert.Empty(t, got)
}

func TestDetectPackagesWithoutTSConfig(t *testing.T) {
	got, err := Spec().DetectPackages(t.Context(), t.TempDir())
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestDetectPackagesCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	got, err := Spec().DetectPackages(ctx, filepath.Join("testdata", "aliases"))
	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, got)
}

func TestStripJSONC(t *testing.T) {
	in := "{\n// line comment\n\"a\": \"http://x//y\", /* block */\n\"b\": [1, 2,],\n}"
	assert.JSONEq(t, `{"a": "http://x//y", "b": [1, 2]}`, string(stripJSONC([]byte(in))))
}

func TestStripJSONCKeepsEscapedQuotes(t *testing.T) {
	in := `{"a": "say \"//hi\"" /* after */}`
	assert.JSONEq(t, `{"a": "say \"//hi\""}`, string(stripJSONC([]byte(in))))
}

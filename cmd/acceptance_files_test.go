package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/regularfile"
)

func TestAcceptanceSourceOverTheSizeCapFailsTheRun(t *testing.T) {
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, map[string]string{
		"src/a.ts":   "export const a = 1;\n",
		"src/big.ts": "",
	})
	require.NoError(t, os.Truncate(filepath.Join(dir, "src", "big.ts"), regularfile.MaxSize+1))

	_, stderr, code := runCdd(t, dir, "check")

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "big.ts")
	assert.Contains(t, stderr, "larger than 16 MiB")
}

func TestAcceptanceConfigOverTheSizeCapIsRefused(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "cdd.config.yaml", "")
	require.NoError(t, os.Truncate(filepath.Join(dir, "cdd.config.yaml"), regularfile.MaxSize+1))

	_, stderr, code := runCdd(t, dir, "check")

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "larger than 16 MiB")
}

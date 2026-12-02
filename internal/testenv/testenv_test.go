package testenv

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHasUnixPermissionsMatchesTheFileSystem(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(path, nil, 0o700))

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, HasUnixPermissions, info.Mode().Perm() == 0o700)
}

func TestSkipOnWindowsSkipsOnlyOnWindows(t *testing.T) {
	ran := false
	t.Run("probe", func(t *testing.T) {
		SkipOnWindows(t, "probe")
		ran = true
	})
	assert.Equal(t, HasUnixPermissions, ran)
}

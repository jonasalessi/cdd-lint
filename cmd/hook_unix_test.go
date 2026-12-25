//go:build unix

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/githook"
)

func TestHookGitRefusesSymlinkedPreCommit(t *testing.T) {
	dir := hookRepo(t)
	outside := t.TempDir()
	canary := filepath.Join(outside, "canary")
	require.NoError(t, os.WriteFile(canary, []byte("#!/bin/sh\necho original\n"), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Dir(defaultHook(dir)), 0o755))
	require.NoError(t, os.Symlink(canary, defaultHook(dir)))

	_, stderr, code := runCdd(t, dir, "hook", "git")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "symlink")
	assert.Contains(t, stderr, "left untouched")

	assert.Equal(t, "#!/bin/sh\necho original\n", readHookFile(t, canary))
	info, err := os.Stat(canary)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "target permissions must stay untouched")
}

func TestHookGitRemoveRefusesSymlinkedPreCommit(t *testing.T) {
	dir := hookRepo(t)
	outside := t.TempDir()
	canary := filepath.Join(outside, "canary")
	body := "#!/bin/sh\n\n" + githook.Block("") + "\n"
	require.NoError(t, os.WriteFile(canary, []byte(body), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Dir(defaultHook(dir)), 0o755))
	require.NoError(t, os.Symlink(canary, defaultHook(dir)))

	_, stderr, code := runCdd(t, dir, "hook", "git", "--remove")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "symlink")
	assert.Contains(t, stderr, "left untouched")

	assert.FileExists(t, canary)
	assert.Equal(t, body, readHookFile(t, canary))
}

func TestHookGitRefusesRepoRelativeHooksDirSymlinkOutsideRepo(t *testing.T) {
	dir := hookRepo(t)
	outside := t.TempDir()
	canary := filepath.Join(outside, "pre-commit")
	body := "#!/bin/sh\n\n" + githook.Block("") + "\n"
	require.NoError(t, os.WriteFile(canary, []byte(body), 0o600))

	require.NoError(t, os.Symlink(outside, filepath.Join(dir, ".githooks")))
	gitRun(t, dir, "config", "core.hooksPath", ".githooks")

	t.Run("install", func(t *testing.T) {
		_, stderr, code := runCdd(t, dir, "hook", "git")
		assert.Equal(t, 1, code)
		assert.Contains(t, stderr, "symlink")
		assert.Contains(t, stderr, "left untouched")
		assert.Equal(t, body, readHookFile(t, canary))
		info, err := os.Stat(canary)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	})

	t.Run("remove", func(t *testing.T) {
		_, stderr, code := runCdd(t, dir, "hook", "git", "--remove")
		assert.Equal(t, 1, code)
		assert.Contains(t, stderr, "symlink")
		assert.Contains(t, stderr, "left untouched")
		assert.FileExists(t, canary)
		assert.Equal(t, body, readHookFile(t, canary))
	})
}

func TestHookGitAllowsExplicitAbsoluteHooksPathOutsideRepo(t *testing.T) {
	dir := hookRepo(t)
	outside := t.TempDir()
	gitRun(t, dir, "config", "core.hooksPath", outside)

	_, stderr, code := runCdd(t, dir, "hook", "git")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.FileExists(t, filepath.Join(outside, "pre-commit"))
}

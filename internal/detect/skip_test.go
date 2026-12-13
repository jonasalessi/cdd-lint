package detect

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// writeFiles lays out files, slash-separated paths to contents, under a new
// directory and returns it.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(content), 0o644))
	}
	return root
}

func TestSkipDirAtAlwaysSkipsVersionControlAndDependencies(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{".git", "node_modules", "vendor", "third_party"} {
		assert.True(t, SkipDirAt(filepath.Join(root, "src", name)), name)
	}
	assert.False(t, SkipDirAt(filepath.Join(root, "src")))
}

func TestSkipDirAtSkipsBuildOutputOnlyBesideABuildManifest(t *testing.T) {
	manifests := []string{
		"pom.xml", "build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts",
		"build.xml", "package.json",
	}
	for _, manifest := range manifests {
		root := writeFiles(t, map[string]string{"app/" + manifest: ""})
		for _, name := range []string{"build", "target", "out", "dist"} {
			assert.True(t, SkipDirAt(filepath.Join(root, "app", name)), "%s beside %s", name, manifest)
			assert.False(t, SkipDirAt(filepath.Join(root, "app", "src", name)), "%s below %s", name, manifest)
		}
	}
}

func TestSkipDirAtEntersAPackageNamedLikeBuildOutput(t *testing.T) {
	root := writeFiles(t, map[string]string{"go.mod": "module m\n", "internal/build/b.go": ""})
	assert.False(t, SkipDirAt(filepath.Join(root, "internal", "build")), "a Go package")
	assert.False(t, SkipDirAt(filepath.Join(root, "src", "main", "java", "com", "acme", "build")), "a Java package")
}

func TestSkipDirSkipsEveryBuildOutputName(t *testing.T) {
	for _, name := range []string{".git", "node_modules", "vendor", "third_party", "build", "dist", "target", "out"} {
		assert.True(t, SkipDir(name), name)
	}
	assert.False(t, SkipDir("src"))
}

func TestLanguagesCountsABuildPackageAndSkipsBuildOutput(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"internal/build/a.alpha": "",
		"web/package.json":       "{}",
		"web/dist/b.alpha":       "",
		"third_party/c.alpha":    "",
	})

	d, err := Languages(context.Background(), root, testSpecs())

	require.NoError(t, err)
	assert.Equal(t, map[config.Language]int{langAlpha: 1}, d.Counts)
}

package detect

import (
	"os"
	"path/filepath"
)

// alwaysSkipped are the directory names a walk never enters: version
// control metadata and dependencies.
var alwaysSkipped = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	"third_party":  true,
}

// buildOutputs are the directory names that hold build output when their
// parent directory holds a build manifest. Elsewhere they are packages like
// any other, such as a Go package internal/build.
var buildOutputs = map[string]bool{
	"build":  true,
	"target": true,
	"out":    true,
	"dist":   true,
}

// buildManifests are the files that make a directory the root of a build.
var buildManifests = []string{
	"pom.xml",
	"build.gradle", "build.gradle.kts",
	"settings.gradle", "settings.gradle.kts",
	"build.xml",
	"package.json",
}

// SkipDirAt reports whether a walk of a project tree never enters the
// directory at path: version control metadata, dependencies, and the build
// output next to a build manifest. Every walk of a project tree, language
// detection, package detection and the analysis, skips the same
// directories.
func SkipDirAt(path string) bool {
	name := filepath.Base(path)
	if alwaysSkipped[name] {
		return true
	}
	return buildOutputs[name] && holdsManifest(filepath.Dir(path))
}

// SkipDir is SkipDirAt for a walk that knows only the directory name: it
// skips every build output directory, whatever its parent holds.
func SkipDir(name string) bool {
	return alwaysSkipped[name] || buildOutputs[name]
}

// holdsManifest reports whether dir holds a build manifest.
func holdsManifest(dir string) bool {
	for _, manifest := range buildManifests {
		if _, err := os.Stat(filepath.Join(dir, manifest)); err == nil {
			return true
		}
	}
	return false
}

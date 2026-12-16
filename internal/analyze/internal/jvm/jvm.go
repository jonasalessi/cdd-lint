// Package jvm holds what the Java and Kotlin analyzers share because it is
// about the JVM rather than about one language: the package-prefix
// detection of Prefixes, the facts both collect (File, Segment, Ref,
// Import), and the Resolve step that groups segments into units and resolves
// names against the project table in the compiler's order. Which types are
// standard library and which a file imports by default differ per
// language, so each analyzer passes its own Platform. Grammar walking stays
// with each analyzer.
package jvm

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/regularfile"
)

// maxFiles caps how many sources Prefixes reads before it settles on the
// prefixes found so far.
const maxFiles = 200

// maxPrefixes caps how many package prefixes Prefixes returns.
const maxPrefixes = 5

// packageRe matches a java or kotlin package declaration; the semicolon is
// optional so one expression covers both.
var packageRe = regexp.MustCompile(`^\s*package\s+([A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*)`)

// Prefixes scans up to maxFiles sources under root whose extension is one of
// exts for package declarations and reduces them with commonPrefixes. A
// missing root or an unreadable file yields no prefixes, not an error. If ctx
// ends during the walk, Prefixes returns the prefixes collected so far with
// the context error.
func Prefixes(ctx context.Context, root string, exts []string) ([]string, error) {
	wanted := map[string]bool{}
	for _, ext := range exts {
		wanted[strings.ToLower(ext)] = true
	}
	pkgs := map[string]bool{}
	read := 0
	walk := func(path string, entry fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			return nil //nolint:nilerr // an unreadable entry is skipped, not fatal
		}
		if entry.IsDir() {
			if path != root && detect.SkipDirAt(path) {
				return filepath.SkipDir
			}
			return nil
		}
		if read >= maxFiles {
			return filepath.SkipAll
		}
		if !wanted[strings.ToLower(filepath.Ext(entry.Name()))] {
			return nil
		}
		read++
		if pkg := declaredPackage(path); pkg != "" {
			pkgs[pkg] = true
		}
		return nil
	}
	err := filepath.WalkDir(root, walk)
	prefixes := commonPrefixes(slices.Sorted(maps.Keys(pkgs)))
	if len(prefixes) > maxPrefixes {
		prefixes = prefixes[:maxPrefixes]
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return prefixes, err
	}
	if err != nil {
		return nil, nil
	}
	return prefixes, nil
}

// declaredPackage returns the package declared in the first 100 lines of the
// file at path, or "".
func declaredPackage(path string) string {
	src, err := regularfile.Read(path)
	if err != nil {
		return ""
	}
	sc := bufio.NewScanner(bytes.NewReader(src))
	for lines := 0; sc.Scan() && lines < 100; lines++ {
		if m := packageRe.FindStringSubmatch(sc.Text()); m != nil {
			return m[1]
		}
	}
	return ""
}

package typescript

import (
	"path"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// moduleOrigin says where an import specifier leads.
type moduleOrigin uint8

const (
	// originProject is a project file of the table.
	originProject moduleOrigin = iota
	// originMissing is an internal specifier no project file answers.
	originMissing
	// originAsset is a stylesheet, image or data file: not code.
	originAsset
	originThirdParty
	originStdlib
)

// location is where an import specifier leads: the project file it names,
// or the origin of a module that is not one.
type location struct {
	spec   string
	scope  string
	origin moduleOrigin
}

// identity is what makes two locations one module: the file of a project
// module, the specifier of any other.
func (m location) identity() location {
	if m.origin == originProject {
		return location{scope: m.scope, origin: m.origin}
	}
	return m
}

// moduleResolver maps import specifiers onto project files: relative
// paths, tsconfig paths and baseUrl, and the configured internal prefixes.
type moduleResolver struct {
	table    *analyze.Table
	config   tsconfig
	prefixes []string
}

// location returns where spec leads from the file from.
func (r *moduleResolver) location(from, spec string) location {
	scope, origin := r.locate(from, spec)
	return location{spec: spec, scope: scope, origin: origin}
}

// locate returns the project file spec names from the file from, or where
// the specifier leads when it is not a project file.
func (r *moduleResolver) locate(from, spec string) (string, moduleOrigin) {
	if candidates, internal := r.internalCandidates(from, spec); internal {
		return r.probeInternal(spec, candidates)
	}
	if candidate, ok := r.config.baseURLCandidate(spec); ok {
		if scope, found := r.probe(candidate); found {
			return scope, originProject
		}
	}
	if isBuiltin(spec) {
		return "", originStdlib
	}
	return "", originThirdParty
}

// internalCandidates returns the root-relative paths an internal specifier
// may stand for, and false when spec is not internal.
func (r *moduleResolver) internalCandidates(from, spec string) ([]string, bool) {
	if isRelative(spec) {
		return []string{relativeTo(from, spec)}, true
	}
	if candidates, ok := r.config.aliasCandidates(spec); ok {
		return candidates, true
	}
	return prefixCandidates(r.prefixes, spec)
}

// probeInternal returns the first candidate that is a project file. An
// internal specifier that names no project file is missing, unless it
// names an asset.
func (r *moduleResolver) probeInternal(spec string, candidates []string) (string, moduleOrigin) {
	for _, candidate := range candidates {
		if scope, found := r.probe(candidate); found {
			return scope, originProject
		}
	}
	if isAsset(spec) {
		return "", originAsset
	}
	return "", originMissing
}

// probe tries the file names the compiler tries for base.
func (r *moduleResolver) probe(base string) (string, bool) {
	if base == ".." || strings.HasPrefix(base, "../") {
		return "", false
	}
	for _, candidate := range fileCandidates(base) {
		if r.table.HasScope(candidate) {
			return candidate, true
		}
	}
	return "", false
}

// isRelative reports whether spec points inside the project by path.
func isRelative(spec string) bool {
	return spec == "." || spec == ".." || strings.HasPrefix(spec, "./") ||
		strings.HasPrefix(spec, "../") || strings.HasPrefix(spec, "/")
}

// relativeTo resolves a relative specifier against the directory of from.
// A root-anchored specifier is relative to the project root.
func relativeTo(from, spec string) string {
	if rooted, ok := strings.CutPrefix(spec, "/"); ok {
		return path.Clean(rooted)
	}
	return path.Clean(path.Join(path.Dir(from), spec))
}

// prefixCandidates returns the paths an import under a configured internal
// prefix may stand for: the rest of the specifier from the root and from
// src/. It reports false when no prefix matches.
func prefixCandidates(prefixes []string, spec string) ([]string, bool) {
	for _, prefix := range prefixes {
		base := strings.TrimSuffix(prefix, "/")
		if base == "" || (spec != base && !strings.HasPrefix(spec, base+"/")) {
			continue
		}
		rest := strings.TrimPrefix(strings.TrimPrefix(spec, base), "/")
		return []string{path.Clean(rest), path.Join(sourceDir, rest)}, true
	}
	return nil, false
}

// sourceDir is the conventional source folder an internal prefix may map
// onto when tsconfig.json does not say.
const sourceDir = "src"

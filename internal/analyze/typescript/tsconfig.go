package typescript

import (
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// tsconfig is what the compiler configuration says about mapping import
// specifiers to project files: the effective baseUrl of tsconfig.json and
// the paths entries of it and of the configurations it references.
type tsconfig struct {
	// baseURL is slash-separated and relative to the root; empty when unset.
	baseURL string
	// aliases are the paths entries, longest prefix first, which is the
	// order the compiler tries them in.
	aliases []pathAlias
}

// pathAlias is one compilerOptions.paths entry.
type pathAlias struct {
	pattern string
	targets []string
	// base is the root-relative directory the targets are relative to.
	base string
}

// newTSConfig makes the settings of the root tsconfig.json root-relative,
// and adds the paths entries of the configurations it references.
func newTSConfig(root string, own pathSettings, referenced []pathSettings) tsconfig {
	cfg := tsconfig{aliases: aliasesOf(root, own)}
	if own.baseURL != "" {
		cfg.baseURL = relativeToRoot(root, own.baseURL)
	}
	for _, s := range referenced {
		cfg.aliases = append(cfg.aliases, aliasesOf(root, s)...)
	}
	slices.SortStableFunc(cfg.aliases, byLongestPrefix)
	return cfg
}

// aliasesOf returns the paths entries of s with root-relative bases, by
// pattern so the order is stable.
func aliasesOf(root string, s pathSettings) []pathAlias {
	base := relativeToRoot(root, s.targetsDir())
	out := make([]pathAlias, 0, len(s.paths))
	for _, pattern := range slices.Sorted(maps.Keys(s.paths)) {
		out = append(out, pathAlias{pattern: pattern, targets: s.paths[pattern], base: base})
	}
	return out
}

// relativeToRoot is the slash-separated path of dir relative to root. A
// directory that cannot be made relative is outside the project.
func relativeToRoot(root, dir string) string {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return ".."
	}
	return filepath.ToSlash(rel)
}

// byLongestPrefix orders aliases by the length of the part before "*",
// longest first, then by pattern.
func byLongestPrefix(a, b pathAlias) int {
	if d := len(starPrefix(b.pattern)) - len(starPrefix(a.pattern)); d != 0 {
		return d
	}
	return strings.Compare(a.pattern, b.pattern)
}

// starPrefix is the part of a paths pattern before its "*".
func starPrefix(pattern string) string {
	prefix, _, _ := strings.Cut(pattern, "*")
	return prefix
}

// aliasPrefixes returns the paths keys with the trailing "*" stripped, so
// "@app/*" becomes "@app/", sorted and without duplicates.
func (c tsconfig) aliasPrefixes() []string {
	out := make([]string, 0, len(c.aliases))
	for _, a := range c.aliases {
		if prefix := strings.TrimSuffix(a.pattern, "*"); prefix != "" {
			out = append(out, prefix)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// aliasCandidates returns the root-relative paths the first matching paths
// entry maps spec to, and whether any entry matched.
func (c tsconfig) aliasCandidates(spec string) ([]string, bool) {
	for _, a := range c.aliases {
		if star, ok := matchPattern(a.pattern, spec); ok {
			return a.substitute(star), true
		}
	}
	return nil, false
}

// matchPattern matches spec against a paths pattern with at most one "*"
// and returns what the "*" stands for.
func matchPattern(pattern, spec string) (string, bool) {
	prefix, suffix, hasStar := strings.Cut(pattern, "*")
	if !hasStar {
		return "", spec == pattern
	}
	fits := len(spec) >= len(prefix)+len(suffix) && strings.HasPrefix(spec, prefix) && strings.HasSuffix(spec, suffix)
	if !fits {
		return "", false
	}
	return spec[len(prefix) : len(spec)-len(suffix)], true
}

// substitute puts star into each target and makes it root-relative.
func (a pathAlias) substitute(star string) []string {
	out := make([]string, 0, len(a.targets))
	for _, t := range a.targets {
		out = append(out, joinRelative(a.base, strings.Replace(t, "*", star, 1)))
	}
	return out
}

// baseURLCandidate returns spec resolved against baseUrl, and false when
// baseUrl is not set.
func (c tsconfig) baseURLCandidate(spec string) (string, bool) {
	if c.baseURL == "" {
		return "", false
	}
	return joinRelative(c.baseURL, spec), true
}

// joinRelative joins a root-relative directory and a path relative to it.
func joinRelative(dir, rel string) string {
	return path.Clean(path.Join(dir, filepath.ToSlash(rel)))
}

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
	aliases aliasIndex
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
	cfg := tsconfig{aliases: newAliasIndex(collectAliases(root, own, referenced))}
	if own.baseURL != "" {
		cfg.baseURL = relativeToRoot(root, own.baseURL)
	}
	return cfg
}

// collectAliases gathers the paths entries of own, then of each referenced
// settings, keeping the first entry of each pattern: the others are never
// tried, and files that share a base would otherwise multiply its entries.
func collectAliases(root string, own pathSettings, referenced []pathSettings) []pathAlias {
	var out []pathAlias
	seen := map[string]bool{}
	for _, s := range append([]pathSettings{own}, referenced...) {
		for _, alias := range aliasesOf(root, s) {
			if !seen[alias.pattern] {
				seen[alias.pattern] = true
				out = append(out, alias)
			}
		}
	}
	return out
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

// aliasPrefixes returns the paths keys with the trailing "*" stripped, so
// "@app/*" becomes "@app/", sorted and without duplicates.
func (c tsconfig) aliasPrefixes() []string {
	var out []string
	for _, pattern := range c.aliases.patterns() {
		if prefix := strings.TrimSuffix(pattern, "*"); prefix != "" {
			out = append(out, prefix)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// aliasCandidates returns the root-relative paths the paths entry the
// compiler tries first maps spec to, and whether any entry matched.
func (c tsconfig) aliasCandidates(spec string) ([]string, bool) {
	return c.aliases.candidates(spec)
}

// substitute puts star into each target and makes it root-relative.
func (a pathAlias) substitute(star string) []string {
	out := make([]string, 0, len(a.targets))
	for _, t := range a.targets {
		out = append(out, joinRelative(a.base, strings.Replace(t, "*", star, 1)))
	}
	return out
}

// suffix is the part of the pattern after its "*".
func (a pathAlias) suffix() string {
	_, suffix, _ := strings.Cut(a.pattern, "*")
	return suffix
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

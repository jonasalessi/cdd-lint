package typescript

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// tsconfigName is the compiler configuration read from the project root.
const tsconfigName = "tsconfig.json"

// tsconfig is the part of tsconfig.json that maps import specifiers to
// project files: compilerOptions.baseUrl and compilerOptions.paths.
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
}

// tsconfigDocument is the JSON shape tsconfig.json is decoded into.
type tsconfigDocument struct {
	CompilerOptions struct {
		BaseURL string              `json:"baseUrl"`
		Paths   map[string][]string `json:"paths"`
	} `json:"compilerOptions"`
}

// readTSConfig reads <root>/tsconfig.json. A missing file, or one that does
// not parse even after comments and trailing commas are removed, is an empty
// configuration rather than an error.
func readTSConfig(root string) (tsconfig, error) {
	data, err := os.ReadFile(filepath.Join(root, tsconfigName))
	if errors.Is(err, fs.ErrNotExist) {
		return tsconfig{}, nil
	}
	if err != nil {
		return tsconfig{}, err
	}
	var doc tsconfigDocument
	if json.Unmarshal(stripJSONC(data), &doc) != nil {
		return tsconfig{}, nil
	}
	return newTSConfig(doc), nil
}

// newTSConfig normalizes a decoded document.
func newTSConfig(doc tsconfigDocument) tsconfig {
	cfg := tsconfig{}
	if base := doc.CompilerOptions.BaseURL; base != "" {
		cfg.baseURL = path.Clean(filepath.ToSlash(base))
	}
	for pattern, targets := range doc.CompilerOptions.Paths {
		cfg.aliases = append(cfg.aliases, pathAlias{pattern: pattern, targets: targets})
	}
	slices.SortFunc(cfg.aliases, byLongestPrefix)
	return cfg
}

// byLongestPrefix orders aliases by the length of the part before "*",
// longest first, then by pattern for a stable order.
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
			return c.substitute(a.targets, star), true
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
func (c tsconfig) substitute(targets []string, star string) []string {
	out := make([]string, 0, len(targets))
	for _, t := range targets {
		out = append(out, c.fromBase(strings.Replace(t, "*", star, 1)))
	}
	return out
}

// fromBase makes a paths target root-relative: targets are relative to
// baseUrl when it is set, else to the directory of tsconfig.json.
func (c tsconfig) fromBase(target string) string {
	return path.Clean(path.Join(c.baseURL, filepath.ToSlash(target)))
}

// baseURLCandidate returns spec resolved against baseUrl, and false when
// baseUrl is not set.
func (c tsconfig) baseURLCandidate(spec string) (string, bool) {
	if c.baseURL == "" {
		return "", false
	}
	return c.fromBase(spec), true
}

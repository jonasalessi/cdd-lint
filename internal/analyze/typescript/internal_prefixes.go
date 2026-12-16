package typescript

import (
	"iter"
	"maps"
	"path"
	"slices"
	"strings"
)

// internalPrefixes are the configured internal prefixes, each as the
// specifier it stands for: the prefix without its trailing "/".
type internalPrefixes struct {
	bases map[string]bool
	// lengths are the lengths of bases, shortest first.
	lengths []int
}

// newInternalPrefixes indexes prefixes. A prefix that stands for no
// specifier, such as "/", is left out.
func newInternalPrefixes(prefixes []string) internalPrefixes {
	bases := map[string]bool{}
	for _, prefix := range prefixes {
		if base := strings.TrimSuffix(prefix, "/"); base != "" {
			bases[base] = true
		}
	}
	return internalPrefixes{bases: bases, lengths: distinctLengths(maps.Keys(bases))}
}

// distinctLengths returns the lengths of keys, shortest first, each once.
func distinctLengths(keys iter.Seq[string]) []int {
	var out []int
	for key := range keys {
		out = append(out, len(key))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// candidates returns the paths an import under an internal prefix may
// stand for: the rest of the specifier from the root and from src/. It
// reports false when no prefix matches.
func (p internalPrefixes) candidates(spec string) ([]string, bool) {
	base, ok := p.shortestBase(spec)
	if !ok {
		return nil, false
	}
	rest := strings.TrimPrefix(spec[len(base):], "/")
	return []string{path.Clean(rest), path.Join(sourceDir, rest)}, true
}

// shortestBase returns the shortest base that spec is, or that spec
// continues with a "/".
func (p internalPrefixes) shortestBase(spec string) (string, bool) {
	for _, n := range p.lengths {
		if n > len(spec) {
			break
		}
		if (n == len(spec) || spec[n] == '/') && p.bases[spec[:n]] {
			return spec[:n], true
		}
	}
	return "", false
}

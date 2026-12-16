package typescript

import (
	"maps"
	"slices"
	"strings"
)

// aliasIndex finds the paths entry the compiler tries first for a
// specifier without trying every entry: the pattern without "*" equal to
// it, else, of the patterns whose part before "*" starts it and whose part
// after "*" ends the rest, the one with the longest part before "*", then
// the first by pattern.
type aliasIndex struct {
	exact map[string]pathAlias
	// starred holds the patterns with a "*" by the part before it, each
	// list in pattern order.
	starred map[string][]pathAlias
	// prefixLengths are the lengths of the keys of starred, longest first.
	prefixLengths []int
}

// newAliasIndex indexes aliases. Of several entries of one pattern, the
// first is kept: it is tried first, so the others are never tried.
func newAliasIndex(aliases []pathAlias) aliasIndex {
	idx := aliasIndex{exact: map[string]pathAlias{}, starred: map[string][]pathAlias{}}
	seen := map[string]bool{}
	for _, a := range aliases {
		if !seen[a.pattern] {
			seen[a.pattern] = true
			idx.add(a)
		}
	}
	idx.order()
	return idx
}

// add indexes one entry under its pattern, or under the part of its
// pattern before "*".
func (idx *aliasIndex) add(a pathAlias) {
	prefix, _, starred := strings.Cut(a.pattern, "*")
	if starred {
		idx.starred[prefix] = append(idx.starred[prefix], a)
	} else {
		idx.exact[a.pattern] = a
	}
}

// order sorts each list of starred by pattern and lists the lengths of its
// keys, longest first.
func (idx *aliasIndex) order() {
	for _, list := range idx.starred {
		slices.SortFunc(list, func(a, b pathAlias) int { return strings.Compare(a.pattern, b.pattern) })
	}
	idx.prefixLengths = distinctLengths(maps.Keys(idx.starred))
	slices.Reverse(idx.prefixLengths)
}

// candidates returns the root-relative paths the entry tried first maps
// spec to, and whether any entry matched.
func (idx aliasIndex) candidates(spec string) ([]string, bool) {
	if a, ok := idx.exact[spec]; ok {
		return a.substitute(""), true
	}
	for _, n := range idx.prefixLengths {
		if a, star, ok := idx.starredMatch(spec, n); ok {
			return a.substitute(star), true
		}
	}
	return nil, false
}

// starredMatch returns the first entry, by pattern, whose part before "*"
// is the first n bytes of spec and whose part after "*" ends the rest, and
// what the "*" stands for.
func (idx aliasIndex) starredMatch(spec string, n int) (pathAlias, string, bool) {
	if n > len(spec) {
		return pathAlias{}, "", false
	}
	for _, a := range idx.starred[spec[:n]] {
		if star, ok := strings.CutSuffix(spec[n:], a.suffix()); ok {
			return a, star, true
		}
	}
	return pathAlias{}, "", false
}

// patterns returns every indexed pattern.
func (idx aliasIndex) patterns() []string {
	out := slices.Collect(maps.Keys(idx.exact))
	for _, list := range idx.starred {
		for _, a := range list {
			out = append(out, a.pattern)
		}
	}
	return out
}

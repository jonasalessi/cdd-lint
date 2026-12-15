package jvm

import (
	"maps"
	"slices"
	"strings"
)

// commonPrefixes reduces package names to the shortest prefixes that still
// tell project areas apart: the longest shared segment prefix plus one more
// segment per branch. {com.acme.billing.api, com.acme.billing.db,
// com.acme.shared} becomes {com.acme.billing, com.acme.shared}.
func commonPrefixes(names []string) []string {
	if len(names) <= 1 {
		return names
	}
	segs := make([][]string, len(names))
	for i, name := range names {
		segs[i] = strings.Split(name, ".")
	}
	shared := segs[0]
	for _, s := range segs[1:] {
		shared = sharedSegments(shared, s)
	}
	if len(shared) == 0 {
		return groupByFirstSegment(names)
	}
	prefix := strings.Join(shared, ".")
	var out []string
	seen := map[string]bool{}
	for _, s := range segs {
		branch := prefix
		if len(s) > len(shared) {
			branch = prefix + "." + s[len(shared)]
		}
		if !seen[branch] {
			seen[branch] = true
			out = append(out, branch)
		}
	}
	slices.Sort(out)
	return out
}

// groupByFirstSegment splits names that share nothing into groups by their
// first segment and reduces each group on its own.
func groupByFirstSegment(names []string) []string {
	groups := map[string][]string{}
	for _, name := range names {
		first, _, _ := strings.Cut(name, ".")
		groups[first] = append(groups[first], name)
	}
	var out []string
	for _, first := range slices.Sorted(maps.Keys(groups)) {
		out = append(out, commonPrefixes(groups[first])...)
	}
	return out
}

// sharedSegments returns the longest common prefix of two segment lists.
func sharedSegments(a, b []string) []string {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			return a[:i]
		}
	}
	return a[:n]
}

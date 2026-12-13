package golang

import (
	"go/build/constraint"
	"strings"
)

// ignoreTag is the build tag that, by convention, no build sets.
const ignoreTag = "ignore"

// buildIgnored reports whether the build constraint in the header of a file,
// the text before its package clause, requires the ignore tag, so that no
// build includes the file.
func buildIgnored(header []byte) bool {
	for line := range strings.Lines(string(header)) {
		line = strings.TrimSpace(line)
		if constraint.IsGoBuild(line) || constraint.IsPlusBuild(line) {
			expr, err := constraint.Parse(line)
			return err == nil && requiresTag(expr, ignoreTag)
		}
	}
	return false
}

// requiresTag reports whether expr holds only when tag is set: it is the tag,
// or an `&&` with an operand that requires it.
func requiresTag(expr constraint.Expr, tag string) bool {
	switch e := expr.(type) {
	case *constraint.TagExpr:
		return e.Tag == tag
	case *constraint.AndExpr:
		return requiresTag(e.X, tag) || requiresTag(e.Y, tag)
	}
	return false
}

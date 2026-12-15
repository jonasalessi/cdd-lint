package golang

import (
	"path"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// assumedName returns the local name a spec without an alias introduces when
// the imported package is outside the project. Go takes it from the package
// clause of the imported package, which the project table holds only for
// the project's own packages, so this is goimports' ImportPathToAssumedName:
// the last element of the path, stepping over a "vN" major-version element,
// without a leading "go-" and cut at the first character an identifier
// cannot hold. A package whose real clause disagrees binds no qualifier the
// walk can match, so its names are not resolved.
func assumedName(importPath string) string {
	base := path.Base(importPath)
	if isMajorVersion(base) && path.Dir(importPath) != "." {
		base = path.Base(path.Dir(importPath))
	}
	base = strings.TrimPrefix(base, "go-")
	if i := strings.IndexFunc(base, notIdentifier); i >= 0 {
		base = base[:i]
	}
	return base
}

// isMajorVersion reports whether a path element is a major-version suffix,
// such as "v2", which names no package.
func isMajorVersion(element string) bool {
	if !strings.HasPrefix(element, "v") {
		return false
	}
	_, err := strconv.Atoi(element[1:])
	return err == nil
}

// notIdentifier reports whether a character cannot appear in a Go
// identifier.
func notIdentifier(ch rune) bool {
	switch {
	case 'a' <= ch && ch <= 'z', 'A' <= ch && ch <= 'Z', '0' <= ch && ch <= '9', ch == '_':
		return false
	case ch >= utf8.RuneSelf:
		return !unicode.IsLetter(ch) && !unicode.IsDigit(ch)
	default:
		return true
	}
}

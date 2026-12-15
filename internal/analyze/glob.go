package analyze

import (
	"fmt"
	"regexp"
	"strings"
)

// compileGlob translates a glob and compiles the result.
func compileGlob(glob string) (*regexp.Regexp, error) {
	expr, err := globExpr(glob)
	if err != nil {
		return nil, err
	}
	compiled, err := regexp.Compile(expr)
	if err != nil {
		return nil, fmt.Errorf("invalid glob %q: %w", glob, err)
	}
	return compiled, nil
}

// globExpr translates a glob into an RE2 expression anchored to the whole
// path. "**/" spans any number of path segments, including none, and a
// trailing "**" spans the rest of the path; "*" and "?" never cross a
// separator; "[...]" is a character class, negated with a leading "!".
func globExpr(glob string) (string, error) {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(glob); {
		switch {
		case strings.HasPrefix(glob[i:], "**/"):
			b.WriteString(`(?:[^/]+/)*`)
			i += len("**/")
		case strings.HasPrefix(glob[i:], "**"):
			b.WriteString(`.*`)
			i += len("**")
		case glob[i] == '*':
			b.WriteString(`[^/]*`)
			i++
		case glob[i] == '?':
			b.WriteString(`[^/]`)
			i++
		case glob[i] == '[':
			n, err := writeClass(&b, glob[i:])
			if err != nil {
				return "", err
			}
			i += n
		default:
			b.WriteString(regexp.QuoteMeta(glob[i : i+1]))
			i++
		}
	}
	b.WriteString("$")
	return b.String(), nil
}

// writeClass copies a glob character class into the expression, turning a
// leading "!" into the RE2 negation, and returns how many bytes of glob it
// consumed.
func writeClass(b *strings.Builder, glob string) (int, error) {
	end := strings.IndexByte(glob[1:], ']')
	if end < 1 {
		return 0, fmt.Errorf("invalid glob %q: unterminated character class", glob)
	}
	body := glob[1 : 1+end]
	b.WriteString("[")
	if rest, ok := strings.CutPrefix(body, "!"); ok {
		b.WriteString("^")
		body = rest
	}
	b.WriteString(body)
	b.WriteString("]")
	return end + 2, nil
}

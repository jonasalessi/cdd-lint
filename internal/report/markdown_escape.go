package report

import "strings"

// markdownCodeSpan wraps s in a CommonMark code span fenced with more
// backticks than any run inside s, padding with spaces when s starts or ends
// with a backtick so the fence cannot merge with the content.
func markdownCodeSpan(s string) string {
	longest, run := 0, 0
	for i := range len(s) {
		if s[i] == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", longest+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		return fence + " " + s + " " + fence
	}
	return fence + s + fence
}

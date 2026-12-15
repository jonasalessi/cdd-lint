package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// outputFileView writes the reporter's output file: null for stdout,
// otherwise the quoted path.
func outputFileView(path *string) string {
	if path == nil {
		return "null"
	}
	return quote(*path)
}

// formatList renders a YAML sequence: " []" inline when empty, otherwise
// one quoted item per line indented by indent spaces.
func formatList(items []string, indent int) string {
	if len(items) == 0 {
		return " []"
	}
	var b strings.Builder
	for _, item := range items {
		fmt.Fprintf(&b, "\n%s- %s", strings.Repeat(" ", indent), quote(item))
	}
	return b.String()
}

// formatDuration prints d in the shortest Go duration syntax that
// time.ParseDuration reads back: "0s", "30s", "5m", "1h30m". Fractions of a
// second fall back to time.Duration.String.
func formatDuration(d time.Duration) string {
	if d == 0 {
		return "0s"
	}
	if d < 0 {
		return "-" + formatDuration(-d)
	}
	if d%time.Second != 0 {
		return d.String()
	}
	h := d / time.Hour
	m := (d % time.Hour) / time.Minute
	s := (d % time.Minute) / time.Second
	var b strings.Builder
	if h > 0 {
		fmt.Fprintf(&b, "%dh", h)
	}
	if m > 0 {
		fmt.Fprintf(&b, "%dm", m)
	}
	if s > 0 {
		fmt.Fprintf(&b, "%ds", s)
	}
	return b.String()
}

// quote returns s as a double-quoted YAML scalar. Go escapes are a subset of
// YAML double-quoted escapes, so strconv.Quote is enough.
func quote(s string) string {
	return strconv.Quote(s)
}

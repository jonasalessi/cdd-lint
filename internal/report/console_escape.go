package report

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// escapeControl spells every rune a terminal could act on, and every invalid
// UTF-8 byte, as its Go escape; printable text passes through unchanged.
func escapeControl(text string) string {
	var out strings.Builder
	for text != "" {
		r, size := utf8.DecodeRuneInString(text)
		if r == utf8.RuneError && size == 1 {
			fmt.Fprintf(&out, `\x%02x`, text[0])
		} else {
			out.WriteString(escapeRune(r))
		}
		text = text[size:]
	}
	return out.String()
}

func escapeRune(r rune) string {
	if unicode.IsPrint(r) {
		return string(r)
	}
	return strings.Trim(strconv.QuoteRune(r), "'")
}

// escapedForConsole is a copy of doc whose project-derived strings carry no
// control characters; doc and its slices are left as they were.
func escapedForConsole(doc Report) Report {
	doc.Root = escapeControl(doc.Root)
	doc.Warnings = escapeAll(doc.Warnings)
	doc.Files = escapeFiles(doc.Files)
	doc.Uncovered = escapeUncovered(doc.Uncovered)
	return doc
}

func escapeAll(texts []string) []string {
	return mapSlice(texts, escapeControl)
}

func mapSlice[T any](list []T, convert func(T) T) []T {
	if list == nil {
		return nil
	}
	out := make([]T, len(list))
	for i, element := range list {
		out[i] = convert(element)
	}
	return out
}

func escapeFiles(files []File) []File {
	return mapSlice(files, func(f File) File {
		f.Path = escapeControl(f.Path)
		f.Warnings = escapeAll(f.Warnings)
		f.Units = mapSlice(f.Units, escapeUnit)
		return f
	})
}

func escapeUnit(u Unit) Unit {
	u.Name = escapeControl(u.Name)
	u.Files = escapeAll(u.Files)
	if u.Occurrences != nil {
		escaped := mapSlice(*u.Occurrences, escapeOccurrence)
		u.Occurrences = &escaped
	}
	return u
}

func escapeOccurrence(o Occurrence) Occurrence {
	o.Path = escapeControl(o.Path)
	return o
}

func escapeUncovered(list []Uncovered) []Uncovered {
	return mapSlice(list, func(u Uncovered) Uncovered {
		u.Example.Path = escapeControl(u.Example.Path)
		return u
	})
}

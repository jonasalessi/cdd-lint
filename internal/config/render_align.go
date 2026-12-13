package config

import "fmt"

// itemCell is one item line before alignment.
type itemCell struct {
	text, comment string
}

// cellWidth is the column the inline comments start at: one past the
// longest item text of the whole section.
func cellWidth(cells [][][]itemCell) int {
	width := 0
	for _, lang := range cells {
		for _, pattern := range lang {
			for _, c := range pattern {
				width = max(width, len(c.text)+1)
			}
		}
	}
	return width
}

// alignPatterns renders the cells of each pattern at the common width.
func alignPatterns(patterns PatternItems, cells [][]itemCell, width int) []patternLines {
	out := make([]patternLines, len(patterns))
	for i, p := range patterns {
		out[i] = patternLines{Pattern: quote(p.Pattern)}
		for _, c := range cells[i] {
			out[i].Lines = append(out[i].Lines, alignedLine(c, width))
		}
	}
	return out
}

// alignedLine pads the text of c to width and appends its comment, if any.
func alignedLine(c itemCell, width int) string {
	if c.comment == "" {
		return c.text
	}
	return fmt.Sprintf("%-*s# %s", width, c.text, c.comment)
}

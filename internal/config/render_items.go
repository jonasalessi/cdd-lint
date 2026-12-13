package config

import (
	"fmt"
	"strconv"
)

// languageItems is the items section of one language.
type languageItems struct {
	Language Language
	Patterns []patternLines
}

// patternLines is one pattern with its aligned item lines.
type patternLines struct {
	Pattern string
	Lines   []string
}

// itemsView lays out every item line and pads them to a common column so
// the inline comments line up across the whole section.
func itemsView(items map[Language]PatternItems, specs []LanguageSpec) []languageItems {
	var out []languageItems
	var cells [][][]itemCell
	for _, spec := range specs {
		if patterns, ok := items[spec.ID]; ok {
			out = append(out, languageItems{Language: spec.ID})
			cells = append(cells, patternCells(spec, patterns))
		}
	}
	width := cellWidth(cells)
	for li := range out {
		out[li].Patterns = alignPatterns(items[out[li].Language], cells[li], width)
	}
	return out
}

// patternCells returns the item cells of every pattern of one language.
func patternCells(spec LanguageSpec, patterns PatternItems) [][]itemCell {
	out := make([][]itemCell, len(patterns))
	for i, p := range patterns {
		out[i] = itemCells(spec, p.Items, i == 0)
	}
	return out
}

// itemCells lists the configured items in the language's order, and on the
// first pattern the supported items it leaves out, as comments.
func itemCells(spec LanguageSpec, items map[ItemID]ItemSetting, withUnused bool) []itemCell {
	var out []itemCell
	for _, id := range spec.Items {
		setting, ok := items[id]
		switch {
		case ok:
			out = append(
				out,
				itemCell{text: fmt.Sprintf("%s: %s", id, formatSetting(setting)), comment: spec.Description(id)},
			)
		case withUnused:
			out = append(out, itemCell{text: fmt.Sprintf("# %s: 1", id), comment: spec.Description(id)})
		}
	}
	return out
}

// formatSetting writes an item setting in its short form when it applies
// to both sides.
func formatSetting(s ItemSetting) string {
	if s.AppliesTo == SideBoth || s.AppliesTo == "" {
		return strconv.Itoa(s.Points)
	}
	return fmt.Sprintf("{points: %d, applies_to: %s}", s.Points, s.AppliesTo)
}

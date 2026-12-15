package config

import (
	"context"
	"slices"
)

// LanguageSpec is everything the configuration side of cdd knows about one
// language: its id, how it is presented, which files belong to it, which
// items its analyzer counts and which constructs each item covers, and the
// wording and defaults cdd init writes for it. Every language ships one
// under internal/analyze/<id>/, and consumers receive the registered specs
// as a slice; there is no global table.
//
// The struct is plain data plus one function, so config stays free of any
// analyzer dependency.
type LanguageSpec struct {
	// ID is the canonical language id used as key in cdd.config.yaml.
	ID Language
	// DisplayName is the label shown in prompts.
	DisplayName string
	// Extensions are the file extensions, dot included, the analyzer reads.
	Extensions []string
	// Items are the items the analyzer counts, in the order cdd init writes
	// them. Any other item is a validation error.
	Items []ItemID
	// Covers lists, per item, the constructs the item counts or explicitly
	// excludes. A sighting of a construct no configured item covers is
	// reported as uncovered.
	Covers map[ItemID][]ConstructID
	// Descriptions is the one-line rule of each item, written into the init
	// template comments.
	Descriptions map[ItemID]string
	// Defaults is what cdd init writes for the language.
	Defaults Defaults
	// PackageExample shows the shape of an internal package prefix.
	PackageExample string
	// LimitExamples are the commented layer overrides rendered under the
	// language's icp-limits entry when it comes first.
	LimitExamples []string
	// DetectPackages guesses the internal package prefixes of the project at
	// root. A missing manifest is not an error; the result is whatever was
	// found.
	DetectPackages func(ctx context.Context, root string) ([]string, error)
	// SharedTable names the project table the language shares with every
	// language that names the same table, because their code compiles
	// together and names each other's types. Empty gives the language a
	// table of its own.
	SharedTable string
}

// Defaults is the section cdd init writes for one language.
type Defaults struct {
	Unit      UnitMode
	Limit     int
	TestLimit int
	Tests     []string
	Exclude   []string
	Items     map[ItemID]ItemSetting
}

// Supports reports whether the analyzer of the language counts id.
func (s LanguageSpec) Supports(id ItemID) bool {
	return slices.Contains(s.Items, id)
}

// Description returns the one-line rule of id for this language.
func (s LanguageSpec) Description(id ItemID) string {
	return s.Descriptions[id]
}

// Covered returns the constructs that the given items cover together.
func (s LanguageSpec) Covered(configured []ItemID) map[ConstructID]bool {
	out := map[ConstructID]bool{}
	for _, id := range configured {
		for _, c := range s.Covers[id] {
			out[c] = true
		}
	}
	return out
}

// FindSpec returns the spec with id, if specs holds one.
func FindSpec(specs []LanguageSpec, id Language) (LanguageSpec, bool) {
	for _, s := range specs {
		if s.ID == id {
			return s, true
		}
	}
	return LanguageSpec{}, false
}

// LanguageIDs returns the ids of specs in the same order.
func LanguageIDs(specs []LanguageSpec) []Language {
	out := make([]Language, len(specs))
	for i, s := range specs {
		out[i] = s.ID
	}
	return out
}

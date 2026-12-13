package jvm

import (
	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// outsideTypesSuffix follows the path in the name of the unit that holds the
// code outside types.
const outsideTypesSuffix = " (outside types)"

// group is the segments one unit is made of, with the keys that name the
// unit itself.
type group struct {
	unit     analyze.Unit
	segments []*Segment
	selfKeys Names
}

// groups splits the file into units by mode: one per top-level type plus one
// for the code outside types, or one for the whole file.
func groups(f *File, path string, mode config.UnitMode) []*group {
	if mode == config.UnitFile {
		return fileGroup(f, path)
	}
	return typeGroups(f, path)
}

// fileGroup makes the whole file one unit; a file with no declaration has
// none.
func fileGroup(f *File, path string) []*group {
	if len(f.Segments) == 0 {
		return nil
	}
	return []*group{{
		unit:     analyze.Unit{Name: path, Kind: analyze.UnitKindFile, Line: 1, Col: 1},
		segments: f.Segments,
		selfKeys: typeKeys(f),
	}}
}

// typeKeys returns the qualified names of the file's top-level types.
func typeKeys(f *File) Names {
	keys := Names{}
	for _, s := range f.Segments {
		if s.Type {
			keys.Add(qualify(f.Package, s.Name))
		}
	}
	return keys
}

// typeGroups makes each top-level type a unit and gathers the code outside
// types into one more, placed where that code starts.
func typeGroups(f *File, path string) []*group {
	var out []*group
	var outside *group
	for _, s := range f.Segments {
		switch {
		case s.Type:
			out = append(out, typeGroup(f.Package, s))
		case outside == nil:
			outside = outsideGroup(path, s)
			out = append(out, outside)
		default:
			outside.segments = append(outside.segments, s)
		}
	}
	return out
}

// typeGroup is the unit of one top-level type.
func typeGroup(pkg string, s *Segment) *group {
	key := analyze.UnitKey{Scope: pkg, Name: s.Name}
	return &group{
		unit:     analyze.Unit{Name: s.Name, Kind: s.Kind, Line: s.Line, Col: s.Col, Key: key},
		segments: []*Segment{s},
		selfKeys: Names{qualify(pkg, s.Name): {}},
	}
}

// outsideGroup starts the unit of the code outside types at its first
// segment.
func outsideGroup(path string, first *Segment) *group {
	return &group{
		unit: analyze.Unit{
			Name: path + outsideTypesSuffix, Kind: analyze.UnitKindOutsideTypes,
			Line: first.Line, Col: first.Col,
		},
		segments: []*Segment{first},
		selfKeys: Names{},
	}
}

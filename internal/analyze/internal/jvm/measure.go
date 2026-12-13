package jvm

import (
	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// measurer turns one group into a finished unit: the counted occurrences of
// its segments plus the coupling and inheritance the table resolves.
type measurer struct {
	scope     unitScope
	path      string
	g         *group
	seen      Names
	unit      analyze.Unit
	sightings []analyze.Sighting
}

// newMeasurer binds the names the group's segments declare.
func newMeasurer(fs *fileScope, path string, g *group) *measurer {
	m := &measurer{
		scope: unitScope{fileScope: fs, local: Names{}, bound: Names{}},
		path:  path, g: g, seen: Names{}, unit: g.unit,
	}
	for _, s := range g.segments {
		m.scope.local.merge(s.Local)
		m.scope.bound.merge(s.Bound)
	}
	return m
}

// measure returns the unit and the sightings its names produced.
func (m *measurer) measure() (analyze.Unit, []analyze.Sighting) {
	for _, s := range m.g.segments {
		m.unit.Occurrences = append(m.unit.Occurrences, s.Occurrences...)
		for _, ref := range s.Refs {
			m.reference(ref)
		}
		for _, ref := range s.Supers {
			m.inherit(ref)
		}
	}
	treesitter.SortOccurrences(m.unit.Occurrences)
	return m.unit, m.sightings
}

// reference charges what one name resolves to.
func (m *measurer) reference(ref Ref) {
	t := m.scope.resolve(ref)
	if m.g.selfKeys.Has(t.key) {
		return
	}
	switch t.kind {
	case targetProjectType:
		m.couple(config.ItemContextualCoupling, t.key, ref.At)
	case targetProjectFunction:
		m.sight(config.ConstructProjectFunction, ref.At)
	case targetStdlib:
		m.couple(config.ItemStdlibCoupling, t.key, ref.At)
	case targetFramework:
		m.couple(config.ItemFrameworkCoupling, t.key, ref.At)
	}
}

// couple adds a keyed coupling occurrence, once per key, and a sighting of
// each distinct project type.
func (m *measurer) couple(item config.ItemID, key string, at treesitter.Span) {
	if m.seen.Has(key) {
		return
	}
	m.seen.Add(key)
	m.add(item, key, at)
	if item == config.ItemContextualCoupling {
		m.sight(config.ConstructProjectType, at)
	}
}

// inherit charges a class supertype that is a project class, the unit's own
// nested classes included.
func (m *measurer) inherit(ref Ref) {
	switch t := m.scope.resolve(ref); t.kind {
	case targetProjectType, targetSelf:
		m.add(config.ItemInheritance, "", ref.At)
	}
}

// add appends one occurrence of item at at.
func (m *measurer) add(item config.ItemID, key string, at treesitter.Span) {
	m.unit.Occurrences = append(m.unit.Occurrences, analyze.Occurrence{
		Item: item, Path: m.path, Key: key, Count: 1,
		Line: at.Line, Col: at.Col, EndLine: at.EndLine, EndCol: at.EndCol,
	})
}

// sight records a construct seen at at.
func (m *measurer) sight(c config.ConstructID, at treesitter.Span) {
	m.sightings = append(m.sightings, analyze.Sighting{Construct: c, Path: m.path, Line: at.Line, Col: at.Col})
}

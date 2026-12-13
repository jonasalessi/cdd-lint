package jvm

import "github.com/jonasalessi/cdd-lint/internal/config"

// heritage charges the class supertypes of one segment of the unit m
// measures.
func heritage(m *measurer, s *Segment) {
	for _, ref := range s.Supers {
		if t := m.scope.resolve(ref); t.kind == targetProjectType || t.kind == targetSelf {
			m.add(config.ItemInheritance, "", ref.At)
		}
	}
	for _, ref := range s.BareSupers {
		bareSuper(m, ref)
	}
}

// bareSuper charges a supertype written without a constructor call when it
// is a project class, and sights it as the extends or the implements it
// turns out to be.
func bareSuper(m *measurer, ref Ref) {
	if !extendsClass(&m.scope, ref) {
		m.sight(config.ConstructImplements, ref.At)
		return
	}
	m.add(config.ItemInheritance, "", ref.At)
	m.sight(config.ConstructExtendsClass, ref.At)
}

// extendsClass reports whether ref names a class of the project: one the
// table records as a class, or one of the unit's own classes.
func extendsClass(scope *unitScope, ref Ref) bool {
	t := scope.resolve(ref)
	if t.kind == targetSelf {
		return scope.classes.Has(ref.Segments[len(ref.Segments)-1])
	}
	return t.isClass()
}

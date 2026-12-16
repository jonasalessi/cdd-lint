package jvm

import (
	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// unresolvedQuestion is the doubt an internal import the table cannot
// resolve raises.
const unresolvedQuestion = "this import looks internal, but no project declaration matches it " +
	"(is the file excluded or outside the scanned tree?); is it a project type?"

// importAudit judges the imports of one file against its scope.
type importAudit struct {
	*fileScope
}

// facts returns the doubts and sightings of the file's imports: an internal
// import that resolves to nothing is a doubt, and an import of a project
// type's member names a project function. It stops once the run ends.
func (a importAudit) facts(f *File, path string) (doubts []analyze.Doubt, sightings []analyze.Sighting) {
	for _, imp := range f.Imports {
		switch {
		case a.stopped():
			return doubts, sightings
		case a.unresolved(imp):
			doubts = append(doubts, unresolvedDoubt(imp, path))
		case a.importsMember(imp):
			sightings = append(sightings, analyze.Sighting{Construct: config.ConstructProjectFunction,
				Path: path, Line: imp.At.Line, Col: imp.At.Col})
		}
	}
	return doubts, sightings
}

// unresolvedDoubt is the doubt of an internal import that resolves to
// nothing: it counts as nothing now, and as coupling if it is a project
// type.
func unresolvedDoubt(imp Import, path string) analyze.Doubt {
	return analyze.Doubt{
		Construct: config.ConstructUnresolvedImport, Question: unresolvedQuestion,
		Path: path, Line: imp.At.Line, Col: imp.At.Col, Instead: config.ItemContextualCoupling,
	}
}

// ownerOf returns the path an import must resolve: the type that holds a
// single static member, or the imported path itself.
func ownerOf(imp Import) string {
	if imp.Static && !imp.OnDemand {
		return parent(imp.Path)
	}
	return imp.Path
}

// unresolved reports whether an import of a project path resolves to
// nothing: neither a declaration nor, on demand, a package of the table.
func (a importAudit) unresolved(imp Import) bool {
	owner := ownerOf(imp)
	if !a.isProjectPath(owner) || lookupPath(a.table, owner).found() {
		return false
	}
	return !imp.OnDemand || !a.table.HasScope(owner)
}

// importsMember reports whether an import brings in the members of a
// project type: a static import of the type on demand, or a single import
// that goes on past the type to a member.
func (a importAudit) importsMember(imp Import) bool {
	t := lookupPath(a.table, imp.Path)
	if imp.OnDemand {
		return imp.Static && t.kind == targetProjectType
	}
	return t.kind == targetProjectType && t.member
}

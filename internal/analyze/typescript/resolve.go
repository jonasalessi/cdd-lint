package typescript

import (
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// unresolvedImportQuestion is the doubt an internal import raises when no
// project file or declaration answers it.
const unresolvedImportQuestion = "Which project file does this import name? cdd cannot resolve it."

// fileResolver turns the facts of one file into units with the project
// table.
type fileResolver struct {
	facts     *fileFacts
	mode      config.UnitMode
	ledger    *ledger
	names     *moduleNames
	couplings *couplings
	arguments *argumentResolver
}

// newFileResolver returns a resolver for facts, whose ledger starts with
// what Collect sighted and doubted.
func newFileResolver(facts *fileFacts, mode config.UnitMode, exports *exportResolver) *fileResolver {
	l := &ledger{path: facts.path, sightings: slices.Clone(facts.sightings), doubts: slices.Clone(facts.doubts)}
	names := &moduleNames{path: facts.path, module: facts.module, exports: exports, symbols: map[string]symbol{}}
	return &fileResolver{
		facts: facts, mode: mode, ledger: l, names: names,
		couplings: &couplings{path: facts.path, mode: mode, names: names, ledger: l},
		arguments: &argumentResolver{names: names, ledger: l},
	}
}

// resolve classifies every recorded name and groups the statements into
// units.
func (r *fileResolver) resolve() analyze.FileResult {
	r.doubtUnresolvedImports()
	segments := make([]segment, len(r.facts.segments))
	for i := range r.facts.segments {
		segments[i] = r.finish(r.facts.segments[i])
	}
	units := groupUnits(r.facts.path, r.mode, segments)
	return analyze.FileResult{Units: units, Sightings: r.ledger.sightings, Doubts: r.ledger.doubts}
}

// doubtUnresolvedImports raises one doubt per import binding that no
// project declaration answers.
func (r *fileResolver) doubtUnresolvedImports() {
	for _, local := range r.facts.module.order {
		if r.names.lookup(local).kind == symUnresolved {
			r.ledger.doubt(config.ConstructUnresolvedImport, unresolvedImportQuestion, r.facts.module.imports[local].at)
		}
	}
}

// finish adds the occurrences that need the table to a segment.
func (r *fileResolver) finish(seg segment) segment {
	r.ledger.open(&seg)
	for _, ref := range seg.refs {
		r.couplings.mention(seg.owner, ref)
	}
	for _, a := range seg.args {
		r.arguments.argument(a)
	}
	for _, ref := range seg.parents {
		r.couplings.parent(ref)
	}
	return seg
}

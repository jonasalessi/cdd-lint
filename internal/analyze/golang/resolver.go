package golang

import (
	"context"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// fileResolver turns one parsed file into measured units, with the names
// resolved against the project table.
type fileResolver struct {
	src   *source
	path  string
	rc    analyze.ResolveContext
	names *names
	rec   *recorder
}

// newFileResolver returns the resolver of one file in the run of ctx.
func newFileResolver(ctx context.Context, src *source, path string, rc analyze.ResolveContext) *fileResolver {
	return &fileResolver{
		src:   src,
		path:  path,
		rc:    rc,
		names: newNames(ctx, src, rc.Table),
		rec:   &recorder{fset: src.fset, path: path},
	}
}

// resolve measures every unit of the file and reports what the rules saw.
func (r *fileResolver) resolve() analyze.FileResult {
	plans := planUnits(r.src, r.path, r.rc)
	units := make([]analyze.Unit, 0, len(plans))
	for _, plan := range plans {
		units = append(units, r.measure(plan))
	}
	if len(units) > 0 {
		r.doubtUnresolvedImports()
	}
	return analyze.FileResult{Units: units, Sightings: r.rec.sightings, Doubts: r.rec.doubts}
}

// measure counts the occurrences of one unit over its nodes.
func (r *fileResolver) measure(plan *unitPlan) analyze.Unit {
	w := &walker{rules: unitRules(r.rec, r.names, r.ownKeys(plan))}
	w.walk(plan.nodes)
	r.rec.drain(&plan.unit)
	return plan.unit
}

// ownKeys are the coupling keys a unit does not count: its own type, and in
// file mode every type declared in the file.
func (r *fileResolver) ownKeys(plan *unitPlan) map[string]bool {
	own := map[string]bool{plan.own: true}
	if r.rc.Mode != config.UnitFile {
		return own
	}
	for _, decl := range r.src.file.Decls {
		for _, spec := range typeSpecs(decl) {
			own[couplingKey(analyze.UnitKey{Scope: r.src.scope, Name: spec.Name.Name})] = true
		}
	}
	return own
}

// unitRules returns a fresh set of rules for one unit, which does not count
// the coupling keys in own.
func unitRules(rec *recorder, n *names, own map[string]bool) []nodeRule {
	return []nodeRule{
		&branches{rec: rec, forms: typeForms{names: n}},
		&loops{rec: rec},
		&logicalOperators{rec: rec},
		newCoupling(rec, n, own),
		&functionArguments{rec: rec, names: n},
		&errorHandling{rec: rec},
		&embedding{rec: rec},
		newVariables(rec),
	}
}

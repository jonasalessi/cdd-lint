package analyze

import (
	"cmp"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// resultBuilder turns the analysis of a run into its result with the rules
// and sides of the selected languages and the enforcement of the run.
type resultBuilder struct {
	languages map[config.Language]languagePlan
	sides     sides
	blocks    bool
}

// build turns the analysis into the run result: the units with code in
// scope, scored and grouped under their declaration file, the file warnings
// of the scope, and the uncovered list.
func (b resultBuilder) build(a analysis, f found) RunResult {
	units := inScope(assemble(a.resolved), f.scope)
	qualifyNames(units, a.tables)
	reports := make([]scoredUnit, len(units))
	for i, u := range units {
		reports[i] = scoredUnit{lang: u.lang, report: b.score(u)}
	}
	files := groupByFile(reports, scopeWarnings(a, f.scope))
	rules := uncoveredRules{covered: b.coveredConstructs(), scoring: b.scoringOf}
	result := RunResult{Files: files, Uncovered: uncovered(rules, units, a.resolved, f.scope)}
	result.Blocked = result.Violations() > 0 && b.blocks
	return result
}

// scoredUnit is one scored unit with its language.
type scoredUnit struct {
	lang   config.Language
	report UnitReport
}

// inScope keeps the units with code in a file in scope.
func inScope(units []*assembledUnit, scope map[string]bool) []*assembledUnit {
	var out []*assembledUnit
	for _, u := range units {
		if slices.ContainsFunc(u.files, func(f string) bool { return scope[f] }) {
			out = append(out, u)
		}
	}
	return out
}

// fileWarnings are the warnings of one file in scope, with its language.
type fileWarnings struct {
	lang     config.Language
	warnings []string
}

// scopeWarnings gathers the Collect and Resolve warnings of the files in
// scope.
func scopeWarnings(a analysis, scope map[string]bool) map[string]fileWarnings {
	out := map[string]fileWarnings{}
	for path, c := range a.facts {
		if scope[path] && len(c.facts.Warnings) > 0 {
			out[path] = fileWarnings{lang: c.lang, warnings: slices.Clone(c.facts.Warnings)}
		}
	}
	for _, r := range a.resolved {
		if scope[r.path] && len(r.result.Warnings) > 0 {
			w := out[r.path]
			out[r.path] = fileWarnings{lang: r.lang, warnings: append(w.warnings, r.result.Warnings...)}
		}
	}
	return out
}

// groupByFile lists the units under their declaration file, in path and
// source order, with the files that only carry warnings.
func groupByFile(units []scoredUnit, warnings map[string]fileWarnings) []FileReport {
	byPath := map[string]*FileReport{}
	for path, w := range warnings {
		byPath[path] = &FileReport{Path: path, Language: w.lang, Warnings: w.warnings}
	}
	for _, u := range units {
		decl := u.report.Files[0]
		if byPath[decl] == nil {
			byPath[decl] = &FileReport{Path: decl, Language: u.lang}
		}
		byPath[decl].Units = append(byPath[decl].Units, u.report)
	}
	return sortedFiles(byPath)
}

// sortedFiles returns the file reports in path order, units in source
// order.
func sortedFiles(byPath map[string]*FileReport) []FileReport {
	out := make([]FileReport, 0, len(byPath))
	for _, f := range byPath {
		slices.SortStableFunc(f.Units, func(a, b UnitReport) int {
			return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col))
		})
		out = append(out, *f)
	}
	slices.SortFunc(out, func(a, b FileReport) int { return cmp.Compare(a.Path, b.Path) })
	return out
}

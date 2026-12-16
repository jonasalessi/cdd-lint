package analyze

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// resolvedFile is one fully collected file after Resolve.
type resolvedFile struct {
	collected
	result FileResult
}

// resolveAll builds the tables and resolves every fully collected file.
func (fa fileAnalysis) resolveAll(ctx context.Context, facts map[string]collected, wanted int) (analysis, error) {
	tables := buildTables(facts, fa.configured.tableNames)
	full := fullFiles(facts)
	resolved, err := runJobs(ctx, fa.pool, full, fa.resolveFile(tables))
	if err != nil {
		return analysis{}, err
	}
	slices.SortFunc(resolved, func(a, b resolvedFile) int { return cmp.Compare(a.path, b.path) })
	a := analysis{facts: facts, resolved: resolved, tables: tables, analyzed: len(resolved)}
	a.missing = wanted - len(resolved)
	return a, nil
}

// fullFiles returns the fully collected files in path order.
func fullFiles(facts map[string]collected) []collected {
	var out []collected
	for _, c := range facts {
		if c.full {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b collected) int { return cmp.Compare(a.path, b.path) })
	return out
}

// resolveFile turns the facts of one file into units with the table its
// language reads.
func (fa fileAnalysis) resolveFile(tables map[config.Language]*Table) jobFunc[collected, resolvedFile] {
	return func(ctx context.Context, analyzers *analyzerSet, c collected) (resolvedFile, error) {
		rc := ResolveContext{Table: tables[c.lang], Mode: fa.languages[c.lang].rules.mode, SideOf: fa.sides.Of}
		result, err := analyzers.get(c.lang).Resolve(ctx, c.facts, rc)
		if err != nil {
			return resolvedFile{}, fmt.Errorf("resolve %s: %w", c.path, err)
		}
		return resolvedFile{collected: c, result: result}, nil
	}
}

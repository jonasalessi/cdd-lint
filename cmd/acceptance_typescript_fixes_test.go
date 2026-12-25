package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// tsDoubtCase is a source that raises a doubt about construct, which
// matters only when item is configured.
type tsDoubtCase struct {
	src, construct, item string
}

var tsDoubtCases = []tsDoubtCase{
	{
		"import { Ghost } from \"./missing\";\nexport const f = (g: Ghost) => g;\n",
		"unresolved_import", "contextual_coupling",
	},
	{"export function f(xs: number[], cb: () => void) { xs.forEach(cb); }\n", "function_argument", "function_argument"},
	{"export function f(o: { a?: boolean }) { o.a &&= true; }\n", "logical_assignment", "logical_operator"},
	{
		"export function f(m: number[][]) { for (const r of m) { r.forEach(() => { while (false) {} }); } }\n",
		"nested_loop", "nested_loop",
	},
}

// tsDoubtListed measures src as src/a.ts in file mode with items and
// reports whether the uncovered list holds a doubt about construct.
func tsDoubtListed(t *testing.T, items map[string]string, src, construct string) bool {
	t.Helper()
	run := measure(
		t,
		acceptanceConfig{lang: acceptanceTS, unit: "file", items: items},
		map[string]string{"src/a.ts": src},
	)
	entry, ok := run.report.uncovered(construct)
	return ok && entry.Reason == "doubt"
}

func TestAcceptanceTypeScriptDoubtIsListedOnlyWhenItsItemIsConfigured(t *testing.T) {
	for _, c := range tsDoubtCases {
		assert.False(t, tsDoubtListed(t, map[string]string{"loop": "1"}, c.src, c.construct), c.construct)
		assert.True(t, tsDoubtListed(t, map[string]string{"loop": "1", c.item: "1"}, c.src, c.construct), c.construct)
	}
}

func TestAcceptanceTypeScriptFunctionArgumentDoubtIsNotListedOnTheTestSide(t *testing.T) {
	items := allItemsAt(acceptanceTS, "1")
	items["function_argument"] = "{points: 1, applies_to: production}"
	cfg := acceptanceConfig{lang: acceptanceTS, unit: "file", items: items, tests: []string{"**/*.test.ts"}}
	run := measure(t, cfg, map[string]string{"src/a.test.ts": tsDoubtCases[1].src})
	_, listed := run.report.uncovered("function_argument")
	assert.False(t, listed, "function_argument adds nothing to a test unit")
}

func TestAcceptanceTypeScriptLoopCoversNestedLoopsAndFunctionArgumentCoversPromiseCatch(t *testing.T) {
	items := map[string]string{"loop": "1", "function_argument": "1"}
	run := measure(t, acceptanceConfig{lang: acceptanceTS, unit: "file", items: items}, map[string]string{
		"src/a.ts": "export function f(m: number[][], p: Promise<void>) {\n" +
			"  for (const r of m) { for (const x of r) { void x; } }\n  return p.catch(() => undefined);\n}\n",
	})
	_, nested := run.report.uncovered("nested_loop")
	assert.False(t, nested, "the loop rule includes nested loops")
	_, promiseCatch := run.report.uncovered("promise_catch")
	assert.False(t, promiseCatch, "the function_argument rule names the catch callback")
}

func TestAcceptanceTypeScriptReexportsResolveToTheDeclaration(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, withFiles(tsModels, map[string]string{
		"src/default.ts": "import { Order } from \"./models/order\";\nexport default Order;\n",
		"src/space.ts":   "export * as models from \"./models/order\";\n",
		"src/mixed.ts":   "export * from \"lodash\";\nexport * from \"./models\";\n",
		"src/a.ts": "import Ticket from \"./default\";\nimport { models } from \"./space\";\n" +
			"import { Plan } from \"./mixed\";\nexport function f(t: Ticket, o: models.Order, p: Plan) { return [t, o, p]; }\n",
	}))
	assert.Equal(t, 2, run.unit(t, outsideTypes("src/a.ts")).count("contextual_coupling"), "Order and Plan")
	_, doubted := run.report.uncovered("unresolved_import")
	assert.False(t, doubted)
}

func TestAcceptanceTypeScriptPathsComeFromAnExtendedConfig(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, withFiles(tsModels, map[string]string{
		"tsconfig.json":             `{"extends": "./config/tsconfig.base"}`,
		"config/tsconfig.base.json": `{"compilerOptions": {"paths": {"#models/*": ["../src/models/*"]}}}`,
		"src/a.ts":                  "import { Order } from \"#models/order\";\nexport function f(o: Order) { return o; }\n",
	}))
	assert.Equal(t, 1, run.unit(t, outsideTypes("src/a.ts")).count("contextual_coupling"))
}

func TestAcceptanceTypeScriptPathsComeFromReferencedConfigs(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, withFiles(tsModels, map[string]string{
		"tsconfig.json":      `{"files": [], "references": [{"path": "./tsconfig.app.json"}]}`,
		"tsconfig.app.json":  `{"extends": "./tsconfig.base.json", "include": ["src"]}`,
		"tsconfig.base.json": `{"compilerOptions": {"baseUrl": ".", "paths": {"@/*": ["src/*"]}}}`,
		"src/a.ts":           "import { Order } from \"@/models/order\";\nexport function f(o: Order) { return o; }\n",
	}))
	assert.Equal(t, 1, run.unit(t, outsideTypes("src/a.ts")).count("contextual_coupling"), "@/ is not a package")
}

func TestAcceptanceTypeScriptTypeOfADeclarationFileIsAProjectType(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, map[string]string{
		"src/types/index.d.ts": "export interface User { id: string }\nexport declare namespace API { type Id = string; }\n",
		"src/a.ts":             "import type { User, API } from \"./types\";\nexport function f(u: User): API.Id { return u.id; }\n",
	})
	assert.Equal(t, 1, run.unit(t, outsideTypes("src/a.ts")).count("contextual_coupling"))
	_, doubted := run.report.uncovered("unresolved_import")
	assert.False(t, doubted)
}

func TestAcceptanceTypeScriptExportDefaultNewlineIsMeasured(t *testing.T) {
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, map[string]string{
		"src/a.ts": "export\ndefault class Q {\n  f(x: number) {\n    if (x) return 1;\n    return 2;\n  }\n}\n",
	})

	run := checkJSON(t, dir)
	assert.Equal(t, 0, run.code)
	assert.Empty(t, run.report.Warnings)
	assert.NotContains(t, run.stdout, "syntax error")
	u := run.unit(t, "src/a.ts")
	assert.Equal(t, 1, u.Line)
	assert.Equal(t, 1, u.count("conditional_branch"))

	stdout, stderr, code := runCdd(t, dir, "check", "--all", "--explain")
	assert.Equal(t, 0, code, "stderr: %s", stderr)
	assert.NotContains(t, stdout, "syntax error")
	assert.NotContains(t, stderr, "syntax error")
	assert.Contains(t, stdout, "src/a.ts:4:5-4:7 conditional_branch +1")
}

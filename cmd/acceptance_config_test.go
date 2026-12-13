package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const fourBranches = "export function f(a: number) {\n" +
	"  if (a > 3) { return 3; } else if (a > 2) { return 2; } else if (a > 1) { return 1; } else { return 0; }\n}\n"

// checkFails runs `cdd check` on a project with config text and returns the
// exit code and stderr.
func checkFails(t *testing.T, config string) (int, string) {
	t.Helper()
	dir := t.TempDir()
	writeFixtureFile(t, dir, "cdd.config.yaml", config)
	writeFixtureFile(t, dir, "src/a.ts", "export const a = 1;\n")
	_, stderr, code := runCdd(t, dir, "check")
	return code, stderr
}

func TestAcceptancePointsAreIntegersPerItem(t *testing.T) { // US-61, US-82
	items := allItemsAt(acceptanceTS, "1")
	items["conditional_branch"] = "3"
	unit := measure(
		t,
		acceptanceConfig{lang: acceptanceTS, unit: "file", items: items, limit: 20},
		map[string]string{"src/a.ts": fourBranches},
	).
		unit(t, "src/a.ts")
	assert.Equal(t, 12, unit.Total)
	for _, item := range unit.Items {
		if item.ID == "conditional_branch" {
			assert.Equal(t, acceptanceItem{ID: "conditional_branch", Count: 4, Points: 3, Subtotal: 12}, item)
		}
	}
}

func TestAcceptanceZeroPointItemsStayInTheBreakdown(t *testing.T) { // US-62
	items := allItemsAt(acceptanceTS, "1")
	items["conditional_branch"] = "0"
	unit := measure(
		t,
		acceptanceConfig{lang: acceptanceTS, unit: "file", items: items},
		map[string]string{"src/a.ts": fourBranches},
	).
		unit(t, "src/a.ts")
	assert.Equal(t, 4, unit.count("conditional_branch"))
	assert.Equal(t, 0, unit.Total)
}

func TestAcceptanceTestsHaveTheirOwnLimit(t *testing.T) { // US-64, US-81
	cfg := acceptanceConfig{lang: acceptanceTS, unit: "file", limit: 3, testLimit: 5, tests: []string{"**/*.test.ts"}}
	run := measure(t, cfg, map[string]string{"src/a.ts": fourBranches, "src/a.test.ts": fourBranches})
	prod, test := run.unit(t, "src/a.ts"), run.unit(t, "src/a.test.ts")
	assert.Equal(t, [3]any{"production", 3, "violation"}, [3]any{prod.Side, prod.Limit, prod.Status})
	assert.Equal(t, [3]any{"test", 5, "ok"}, [3]any{test.Side, test.Limit, test.Status})
}

func TestAcceptanceProductionLimitAppliesToTestsByDefault(t *testing.T) { // US-65
	cfg := acceptanceConfig{lang: acceptanceTS, unit: "file", limit: 3, tests: []string{"**/*.test.ts"}}
	test := measure(t, cfg, map[string]string{"src/a.test.ts": fourBranches}).unit(t, "src/a.test.ts")
	assert.Equal(t, 3, test.Limit)
}

func TestAcceptanceInvalidConfigsAreRejected(t *testing.T) { // US-66, US-67, US-71
	base := acceptanceConfig{lang: acceptanceTS, unit: "file"}
	cases := map[string]string{
		"test limit without tests": acceptanceConfig{lang: acceptanceTS, unit: "file", testLimit: 10}.yaml(),
		"side item without tests": acceptanceConfig{lang: acceptanceTS, unit: "file",
			items: map[string]string{"loop": "{points: 1, applies_to: test}"}}.yaml(),
		"unknown key": base.yaml() + "color: blue\n",
		"negative points": acceptanceConfig{
			lang:  acceptanceTS,
			unit:  "file",
			items: map[string]string{"loop": "-1"},
		}.yaml(),
		"limit below one": acceptanceConfig{lang: acceptanceTS, unit: "file", limit: -1}.yaml(),
		"unsupported item": acceptanceConfig{
			lang:  acceptanceTS,
			unit:  "file",
			items: map[string]string{"error_check": "1"},
		}.yaml(),
		"unknown unit mode": acceptanceConfig{lang: acceptanceTS, unit: "class"}.yaml(),
		"no item":           acceptanceConfig{lang: acceptanceTS, unit: "file", items: map[string]string{}}.yaml(),
		"duplicate item key": acceptanceConfig{
			lang:  acceptanceTS,
			unit:  "file",
			items: map[string]string{"loop": "1\n      loop: 2"},
		}.yaml(),
	}
	for name, config := range cases {
		t.Run(name, func(t *testing.T) {
			code, stderr := checkFails(t, config)
			assert.NotEqual(t, 0, code, "stderr: %s", stderr)
			assert.NotEmpty(t, stderr)
		})
	}
}

func TestAcceptanceVersionOneAsksForANewInit(t *testing.T) { // US-71
	code, stderr := checkFails(t, "version: 1\nproject_type: greenfield\n")
	assert.NotEqual(t, 0, code)
	assert.Contains(t, stderr, "cdd init")
}

func TestAcceptanceOneItemIsEnough(t *testing.T) { // US-68
	run := measure(t, acceptanceConfig{lang: acceptanceTS, unit: "file", items: map[string]string{"loop": "1"}},
		map[string]string{"src/a.ts": "export function f() { while (false) {} }\n"})
	assert.Equal(t, 0, run.code, "stderr: %s", run.stderr)
	assert.Equal(t, 1, run.unit(t, "src/a.ts").count("loop"))
}

func TestAcceptanceExcludeWinsOverTests(t *testing.T) { // US-69
	cfg := acceptanceConfig{
		lang:    acceptanceTS,
		unit:    "file",
		tests:   []string{"**/*.test.ts"},
		exclude: []string{"src/skip.test.ts"},
	}
	run := measure(t, cfg, map[string]string{"src/a.ts": "export const a = 1;\n", "src/skip.test.ts": fourBranches})
	assert.False(t, run.hasUnit("src/skip.test.ts"))
}

func TestAcceptancePerPathOverridesPointsAndLimits(t *testing.T) { // US-70
	text := acceptanceConfig{lang: acceptanceTS, unit: "file", limit: 3}.yaml()
	text = replaceOnce(t, text, "    \".*\": 3\n", "    \".*\": 3\n    \"src/legacy/.*\": 30\n")
	text = replaceOnce(t, text, "icp-limits:\n", "    \"src/dto/.*\":\n      conditional_branch: 0\nicp-limits:\n")
	dir := t.TempDir()
	writeFixtureFile(t, dir, "cdd.config.yaml", text)
	writeFixtureFile(t, dir, "tsconfig.json", "{}")
	writeFixtureFile(t, dir, "src/legacy/a.ts", fourBranches)
	writeFixtureFile(t, dir, "src/dto/b.ts", fourBranches)
	run := checkJSON(t, dir)
	assert.Equal(t, 30, run.unit(t, "src/legacy/a.ts").Limit)
	dto := run.unit(t, "src/dto/b.ts")
	assert.Equal(t, 4, dto.count("conditional_branch"))
	assert.Equal(t, 0, dto.Total)
}

func TestAcceptanceNestedConfigIsIgnoredWithAWarning(t *testing.T) { // US-76
	cfg := acceptanceConfig{lang: acceptanceTS, unit: "file", exclude: []string{"fixtures/**"}}
	dir := acceptanceProject(t, cfg, map[string]string{
		"src/a.ts":                   "export const a = 1;\n",
		"sub/cdd.config.yaml":        cfg.yaml(),
		"sub/b.ts":                   "export const b = 1;\n",
		"fixtures/x/cdd.config.yaml": cfg.yaml(),
	})
	run := checkJSON(t, dir)
	assert.True(t, run.hasUnit("sub/b.ts"), "the root config measures sub/ too")
	assert.Contains(t, run.stderr+joinWarnings(run.report), "sub/cdd.config.yaml")
	assert.NotContains(t, run.stderr+joinWarnings(run.report), "fixtures/x/cdd.config.yaml")
}

package report

import (
	"flag"
	"os"
	"path/filepath"
	"time"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// update rewrites the golden files from the fixtures below; UPDATE_GOLDEN=1
// does the same.
var update = flag.Bool("update", false, "rewrite golden files")

func updateGolden() bool {
	return *update || os.Getenv("UPDATE_GOLDEN") == "1"
}

// goldenNames maps a reporter format to the base name of its golden files;
// a partial run adds the "-partial" suffix.
var goldenNames = map[string]string{
	config.FormatConsole:  "console.txt",
	config.FormatJSON:     "report.json",
	config.FormatXML:      "report.xml",
	config.FormatMarkdown: "report.md",
}

// goldenPath locates the golden file of format for one of the fixtures.
func goldenPath(format, suffix string) string {
	name := goldenNames[format]
	ext := filepath.Ext(name)
	return filepath.Join("testdata", "golden", name[:len(name)-len(ext)]+suffix+ext)
}

// fixtureElapsed is fixed so the goldens never depend on the clock.
const fixtureElapsed = 1234 * time.Millisecond

// fixtureLanguage is the language id the fixture files carry; the report
// package never interprets it.
const fixtureLanguage = config.Language("typescript")

// goldenCase is one golden fixture: the run it renders and the options it
// renders with.
type goldenCase struct {
	res  analyze.RunResult
	opts Options
}

// goldenCases pairs every golden-file suffix with the report it renders.
func goldenCases() map[string]goldenCase {
	return map[string]goldenCase{
		"":         {res: fullRun()},
		"-all":     {res: fullRun(), opts: Options{All: true}},
		"-partial": {res: partialRun()},
		"-explain": {res: fullRun(), opts: Options{All: true, Explain: true}},
	}
}

// occurrence builds one scored construct for the fixtures.
func occurrence(id config.ItemID, path string, line, col, points int) analyze.OccurrenceReport {
	return analyze.OccurrenceReport{
		Occurrence: analyze.Occurrence{
			Item: id, Path: path, Line: line, Col: col, EndLine: line, EndCol: col + 4, Count: 1,
		},
		Points: points,
	}
}

// item is one breakdown line.
func item(id config.ItemID, count, points int) analyze.ItemScore {
	return analyze.ItemScore{Item: id, Count: count, Points: points, Subtotal: count * points}
}

// fullRun is a finished blocking run over three files: a violation that
// spans two files, a unit at its limit, a unit within it, a test unit, one
// file warning and the uncovered list.
func fullRun() analyze.RunResult {
	return analyze.RunResult{
		Root:    "/projects/shop",
		Blocked: true,
		Files: []analyze.FileReport{
			{
				Path:     "src/checkout.ts",
				Language: fixtureLanguage,
				Units:    []analyze.UnitReport{outsideTypesUnit(), checkoutServiceUnit()},
				Warnings: []string{"unsupported syntax at 42:7, unit skipped"},
			},
			{Path: "src/money.test.ts", Language: fixtureLanguage, Units: []analyze.UnitReport{moneyTestUnit()}},
			{Path: "src/money.ts", Language: fixtureLanguage, Units: []analyze.UnitReport{moneyUnit()}},
		},
		Uncovered: []analyze.Uncovered{
			{Language: fixtureLanguage, Construct: config.ConstructDecorator, Count: 2,
				Example: analyze.Location{Path: "src/checkout.ts", Line: 11}, Reason: analyze.ReasonNotCovered},
			{Language: fixtureLanguage, Construct: config.ConstructLogicalAssignment, Count: 1,
				Example: analyze.Location{Path: "src/money.ts", Line: 4}, Reason: analyze.ReasonDoubt,
				Question: "Is &&= a logical operator?"},
		},
		Elapsed: fixtureElapsed,
	}
}

// partialRun is a run the timeout cut short before any file was analyzed.
func partialRun() analyze.RunResult {
	return analyze.RunResult{
		Root:    "/projects/shop",
		Partial: true,
		Elapsed: fixtureElapsed,
	}
}

// checkoutServiceUnit is the violation; a member lives in a second file.
func checkoutServiceUnit() analyze.UnitReport {
	return analyze.UnitReport{
		Name: "CheckoutService", Kind: "class", Line: 12, Col: 1,
		Files: []string{"src/checkout.ts", "src/checkout.extra.ts"},
		Side:  config.SideProduction, Limit: 7, Total: 9, Status: analyze.StatusViolation,
		Items: []analyze.ItemScore{
			item(config.ItemConditionalBranch, 4, 1),
			item(config.ItemLogicalOperator, 1, 1),
			item(config.ItemOptionalChaining, 3, 0),
			item(config.ItemContextualCoupling, 2, 2),
			item(config.ItemInheritance, 0, 1),
		},
		Occurrences: []analyze.OccurrenceReport{
			occurrence(config.ItemConditionalBranch, "src/checkout.ts", 14, 5, 1),
			occurrence(config.ItemContextualCoupling, "src/checkout.ts", 15, 9, 2),
			occurrence(config.ItemConditionalBranch, "src/checkout.extra.ts", 3, 3, 1),
		},
	}
}

// outsideTypesUnit is exactly at its limit.
func outsideTypesUnit() analyze.UnitReport {
	return analyze.UnitReport{
		Name:   "src/checkout.ts (outside types)",
		Kind:   analyze.UnitKindOutsideTypes,
		Line:   3,
		Col:    1,
		Files:  []string{"src/checkout.ts"},
		Side:   config.SideProduction,
		Limit:  7,
		Total:  7,
		Status: analyze.StatusAtLimit,
		Items: []analyze.ItemScore{
			item(config.ItemConditionalExpression, 3, 1),
			item(config.ItemFunctionArgument, 4, 1),
		},
	}
}

// moneyUnit stays within its limit.
func moneyUnit() analyze.UnitReport {
	return analyze.UnitReport{
		Name: "Money", Kind: "class", Line: 1, Col: 1, Files: []string{"src/money.ts"},
		Side: config.SideProduction, Limit: 7, Total: 2, Status: analyze.StatusOK,
		Items: []analyze.ItemScore{item(config.ItemConditionalBranch, 2, 1)},
	}
}

// moneyTestUnit is a test unit with its own limit and nothing counted.
func moneyTestUnit() analyze.UnitReport {
	return analyze.UnitReport{
		Name: "src/money.test.ts", Kind: analyze.UnitKindFile, Line: 1, Col: 1, Files: []string{"src/money.test.ts"},
		Side: config.SideTest, Limit: 10, Total: 0, Status: analyze.StatusOK,
		Items: []analyze.ItemScore{item(config.ItemConditionalBranch, 0, 1)},
	}
}

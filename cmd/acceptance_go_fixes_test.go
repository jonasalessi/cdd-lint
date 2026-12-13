package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// goUnprovenErrorCheck has the error-check shape on a name that comes from a
// call, so nothing proves it is an error.
const goUnprovenErrorCheck = `func f() int {
	p := load()
	if p != nil {
		return 1
	}
	return 0
}

func load() *int { return nil }
`

func TestAcceptanceGoUnprovenErrorCheckIsABranchAndADoubtWhenThePointsDiffer(t *testing.T) {
	items := allItemsAt(acceptanceGo, "1")
	items["error_check"] = "2"
	run := measure(t, acceptanceConfig{lang: acceptanceGo, items: items}, map[string]string{
		"pkg/a.go": "package pkg\n\n" + goUnprovenErrorCheck,
	})

	assert.Equal(t, 1, run.unit(t, outsideTypes("pkg/a.go")).count("conditional_branch"))
	entry, ok := run.report.uncovered("error_check")
	require.True(t, ok)
	assert.Equal(t, "doubt", entry.Reason)
	assert.Contains(
		t,
		entry.Question,
		"The if counts as a conditional_branch, and would be an error_check if p is an error",
	)
}

func TestAcceptanceGoUnprovenErrorCheckIsNoDoubtWhenBothItemsGiveTheSamePoints(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
		"pkg/a.go": "package pkg\n\n" + goUnprovenErrorCheck,
	})

	_, ok := run.report.uncovered("error_check")
	assert.False(t, ok)
}

func TestAcceptanceGoNilCheckOnAPointerParameterIsABranchAndNoDoubt(t *testing.T) {
	items := allItemsAt(acceptanceGo, "1")
	items["error_check"] = "2"
	run := measure(t, acceptanceConfig{lang: acceptanceGo, items: items}, map[string]string{
		"pkg/a.go": "package pkg\n\nfunc f(p *int) int {\n\tif p != nil {\n\t\treturn *p\n\t}\n\treturn 0\n}\n",
	})

	assert.Equal(t, 1, run.unit(t, outsideTypes("pkg/a.go")).count("conditional_branch"))
	_, ok := run.report.uncovered("error_check")
	assert.False(t, ok, "a *int is never an error")
}

func TestAcceptanceGoRecoverIsUncoveredAndDeferIsCovered(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
		"pkg/a.go": "package pkg\n\nfunc f() {\n\tdefer func() {\n\t\t_ = recover()\n\t}()\n}\n",
	})

	entry, ok := run.report.uncovered("recover")
	require.True(t, ok, "no Go item names recover")
	assert.Equal(t, "not_covered", entry.Reason)
	assert.Equal(t, 5, entry.Example.Line)
	_, deferListed := run.report.uncovered("defer")
	assert.False(t, deferListed, "function_argument names the target of a defer")
}

func TestAcceptanceGoProvenFunctionArgumentsCountAndFieldsRaiseNoDoubt(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceGo, limit: 20}, map[string]string{
		"pkg/a.go": `package pkg

import "example.com/m/lib"

type Handler func()

type Order struct{ ID int }

type Tag struct{}

func (Tag) ID() int { return 0 }

func run(fs ...any) {}

func f(h Handler, c *lib.Client, o Order) {
	g := func() {}
	run(g, h, c.Do, o.ID)
}
`,
		"lib/lib.go": "package lib\n\ntype Client struct{}\n\nfunc (c *Client) Do() {}\n",
	})

	assert.Equal(t, 3, run.unit(t, outsideTypes("pkg/a.go")).count("function_argument"), "g, h and c.Do")
	_, doubted := run.report.uncovered("function_argument")
	assert.False(t, doubted, "o.ID is a field of a struct that embeds nothing")
}

func TestAcceptanceGoImportBindsThePackageClauseNameOfAProjectPackage(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
		"lib/moneykit/gen.go":   "//go:build ignore\n\npackage main\n\nfunc main() {}\n",
		"lib/moneykit/money.go": "package money\n\ntype Money struct{}\n",
		"pkg/a.go": "package pkg\n\nimport \"example.com/m/lib/moneykit\"\n\n" +
			"type Cart struct{ total money.Money }\n",
	})

	assert.Equal(t, 1, run.unit(t, "Cart").count("contextual_coupling"))
}

func TestAcceptanceGoLoopInAFuncLiteralInsideALoopIsNotNestedButADoubt(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
		"pkg/a.go": "package pkg\n\nfunc f(xs []int) {\n\tfor range xs {\n\t\tgo func() {\n" +
			"\t\t\tfor range xs {\n\t\t\t}\n\t\t}()\n\t}\n}\n",
	})

	unit := run.unit(t, outsideTypes("pkg/a.go"))
	assert.Equal(t, 2, unit.count("loop"))
	assert.Equal(t, 0, unit.count("nested_loop"))
	entry, ok := run.report.uncovered("nested_loop")
	require.True(t, ok)
	assert.Equal(t, "doubt", entry.Reason)
	assert.Equal(t, 6, entry.Example.Line)
	assert.Contains(t, entry.Question, "A loop encloses the func literal the loop runs in")
}

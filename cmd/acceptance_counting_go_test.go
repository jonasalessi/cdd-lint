package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// goUnit measures one Go file pkg/a.go made of body under package pkg and
// returns its outside-types unit.
func goUnit(t *testing.T, cfg acceptanceConfig, body string) acceptanceUnit {
	t.Helper()
	run := measure(t, cfg, map[string]string{"pkg/a.go": "package pkg\n\n" + body})
	return run.unit(t, outsideTypes("pkg/a.go"))
}

const goEarlyReturn = `import "errors"

func f() error {
	if err := errors.New("x"); err != nil {
		return err
	}
	return nil
}
`

func TestAcceptanceGoEarlyReturnIsAnErrorCheck(t *testing.T) { // US-32
	unit := goUnit(t, acceptanceConfig{lang: acceptanceGo}, goEarlyReturn)
	assert.Equal(t, 1, unit.count("error_check"))
	assert.Equal(t, 0, unit.count("conditional_branch"))
}

func TestAcceptanceGoOtherErrorIfsAreBranches(t *testing.T) { // US-33
	unit := goUnit(t, acceptanceConfig{lang: acceptanceGo}, `import "fmt"

func f(err error) error {
	if err != nil {
		fmt.Println(err)
		return err
	}
	if err != nil {
		return err
	} else {
		return nil
	}
}
`)
	assert.Equal(t, 0, unit.count("error_check"))
	assert.Equal(t, 3, unit.count("conditional_branch"))
}

func TestAcceptanceGoErrorCheckIsABranchWhenNotConfigured(t *testing.T) { // US-34
	items := allItemsAt(acceptanceGo, "1")
	delete(items, "error_check")
	unit := goUnit(t, acceptanceConfig{lang: acceptanceGo, items: items}, goEarlyReturn)
	assert.Equal(t, 1, unit.count("conditional_branch"))
}

func TestAcceptanceGoCaseKeywordsInSwitchesAndSelects(t *testing.T) { // US-19
	unit := goUnit(t, acceptanceConfig{lang: acceptanceGo}, `func f(k int, v any, a, b chan int) int {
	switch k {
	case 1, 2:
		return 1
	default:
		return 0
	}
	switch v.(type) {
	case int:
	case string:
	}
	select {
	case <-a:
	case <-b:
	}
	return 0
}
`)
	assert.Equal(t, 6, unit.count("switch_case"))
}

func TestAcceptanceGoGoAndDeferTargetsAreNotArguments(t *testing.T) { // US-39
	unit := goUnit(t, acceptanceConfig{lang: acceptanceGo}, `import "sort"

func f(xs []int) {
	go func() {}()
	defer func() {}()
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
}
`)
	assert.Equal(t, 1, unit.count("function_argument"))
}

func TestAcceptanceGoEmbeddingIsUncoveredWithoutCoupling(t *testing.T) { // US-78
	items := allItemsAt(acceptanceGo, "1")
	delete(items, "contextual_coupling")
	run := measure(t, acceptanceConfig{lang: acceptanceGo, items: items}, map[string]string{
		"pkg/a.go": "package pkg\n\ntype Owner struct{ Name string }\n\ntype Cart struct {\n\tOwner\n}\n",
	})
	entry, ok := run.report.uncovered("embedding")
	require.True(t, ok, "no configured item mentions embedding")
	assert.Equal(t, 1, entry.Count)
	assert.Equal(t, 6, entry.Example.Line)
}

func TestAcceptanceGoUnresolvedInternalImportIsADoubtThatCountsNothing(t *testing.T) { // US-74, US-78
	items := allItemsAt(acceptanceGo, "1")
	items["framework_coupling"] = "1"
	items["stdlib_coupling"] = "1"
	run := measure(t, acceptanceConfig{lang: acceptanceGo, items: items}, map[string]string{
		"pkg/a.go": "package pkg\n\nimport \"example.com/m/gone\"\n\nfunc F() int { return gone.Value() }\n",
	})
	unit := run.unit(t, outsideTypes("pkg/a.go"))
	assert.Zero(t, unit.Total, "a doubt counts nothing")
	_, doubted := run.report.uncovered("unresolved_import")
	assert.True(t, doubted)
}

func TestAcceptanceGoPackageVarWithAFuncLiteralIsMeasured(t *testing.T) { // US-6
	unit := goUnit(t, acceptanceConfig{lang: acceptanceGo}, `var pick = func(a bool) int {
	if a {
		return 1
	}
	return 0
}
`)
	assert.Equal(t, 1, unit.count("conditional_branch"))
}

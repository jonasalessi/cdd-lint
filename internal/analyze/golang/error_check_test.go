package golang

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// shortAssignErrorCheck is the plain early return of the Go template.
const shortAssignErrorCheck = `func f() error {
	if err := g(); err != nil {
		return err
	}
	return nil
}

func g() error { return nil }
`

func TestErrorCheckWithShortAssignmentIsOneErrorCheckAndNoBranch(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(shortAssignErrorCheck)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemErrorCheck:        1,
		config.ItemConditionalBranch: 0,
	})
}

func TestErrorCheckIsABranchWhenErrorCheckIsNotConfigured(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(shortAssignErrorCheck)}, withoutItem(config.ItemErrorCheck))

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemErrorCheck:        0,
		config.ItemConditionalBranch: 1,
	})
}

func TestErrorCheckWithElseIsABranchOnly(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(err error) int {
	if err != nil {
		return 1
	} else {
		return 0
	}
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemErrorCheck:        0,
		config.ItemConditionalBranch: 2,
	})
}

func TestErrorCheckWithTwoStatementsIsABranch(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(err error) error {
	if err != nil {
		println(err)
		return err
	}
	return nil
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemErrorCheck:        0,
		config.ItemConditionalBranch: 1,
	})
}

func TestErrorCheckWithALogicalConditionIsABranch(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(err error, ok bool) error {
	if err != nil && ok {
		return err
	}
	return nil
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemErrorCheck:        0,
		config.ItemConditionalBranch: 1,
		config.ItemLogicalOperator:   1,
	})
}

func TestErrorCheckOnAParameterDeclaredAsError(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(failure error) error {
	if failure != nil {
		return failure
	}
	return nil
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemErrorCheck:        1,
		config.ItemConditionalBranch: 0,
	})
}

func TestErrorCheckOnTheLastResultOfACall(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f() (int, error) {
	n, failure := g()
	if failure != nil {
		return 0, failure
	}
	return n, nil
}

func g() (int, error) { return 0, nil }
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemErrorCheck: 1,
	})
}

// unprovenErrorCheck compares with nil a name whose type nothing proves.
const unprovenErrorCheck = `func f() int {
	p := load()
	if p != nil {
		return 1
	}
	return 0
}

func load() *int { return nil }
`

func TestUnprovenErrorCheckIsABranchAndADoubt(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(unprovenErrorCheck)}, withPoints(config.ItemErrorCheck, 2))

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemErrorCheck:        0,
		config.ItemConditionalBranch: 1,
	})
	doubt, ok := uncovered(res, config.ConstructErrorCheck)
	require.True(t, ok, "the unproven error check is a doubt")
	assert.Equal(t, 1, doubt.Count)
	assert.Contains(t, doubt.Question, "is p an error?")
	assert.Contains(
		t,
		doubt.Question,
		"The if counts as a conditional_branch, and would be an error_check if p is an error",
	)
}

func TestUnprovenErrorCheckIsNoDoubtWhenBothItemsGiveTheSamePoints(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(unprovenErrorCheck)})

	_, ok := uncovered(res, config.ConstructErrorCheck)
	assert.False(t, ok, "a conditional_branch and an error_check add the same")
}

func TestUnprovenErrorCheckIsNoDoubtWithoutErrorCheck(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(unprovenErrorCheck)}, withoutItem(config.ItemErrorCheck))

	_, ok := uncovered(res, config.ConstructErrorCheck)
	assert.False(t, ok)
}

func TestErrorCheckWithNilOnTheLeftIsOneErrorCheck(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(err error) error {
	if nil != err {
		return err
	}
	return nil
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemErrorCheck:        1,
		config.ItemConditionalBranch: 0,
	})
}

func TestComparisonWithASentinelErrorIsABranch(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`import "io"

func f(err error) error {
	if err != io.EOF {
		return err
	}
	return nil
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemErrorCheck:        0,
		config.ItemConditionalBranch: 1,
	})
}

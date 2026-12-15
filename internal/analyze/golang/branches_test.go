package golang

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestIfElseIfElseIsThreeBranches(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(x int) int {
	if x > 1 {
		return 1
	} else if x > 0 {
		return 2
	} else {
		return 3
	}
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemConditionalBranch: 3,
	})
}

func TestIfWithElseIsTwoBranches(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(x int) int {
	if x > 1 {
		return 1
	} else {
		return 3
	}
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemConditionalBranch: 2,
	})
}

func TestSwitchCaseWithTwoValuesAndDefaultIsTwo(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(x int) int {
	switch x {
	case 1, 2:
		return 1
	default:
		return 0
	}
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemSwitchCase:        2,
		config.ItemConditionalBranch: 0,
	})
}

func TestTypeSwitchCasesCount(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(v any) int {
	switch v.(type) {
	case int, int64:
		return 1
	case string:
		return 2
	}
	return 0
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemSwitchCase: 2,
	})
}

func TestSelectCasesAndDefaultCount(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(a, b chan int) int {
	select {
	case v := <-a:
		return v
	case b <- 1:
		return 1
	default:
		return 0
	}
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemSwitchCase: 3,
	})
}

func TestEveryForIsOneLoopAndAnInnerForIsNested(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(xs []int) {
	for i := 0; i < 3; i++ {
		for range xs {
		}
	}
	for {
		break
	}
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemLoop:       3,
		config.ItemNestedLoop: 1,
	})
}

// loopInALiteralInsideALoop runs a loop in a func literal that a loop
// encloses, and a loop nested in that one.
const loopInALiteralInsideALoop = `func f(xs []int) {
	for range xs {
		g := func() {
			for range xs {
				for range xs {
				}
			}
		}
		g()
	}
}
`

func TestLoopInAFuncLiteralInsideALoopIsNotNestedButADoubt(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(loopInALiteralInsideALoop)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemLoop:       3,
		config.ItemNestedLoop: 1,
	})
	entry, ok := uncovered(res, config.ConstructNestedLoop)
	require.True(t, ok)
	assert.Equal(t, analyze.ReasonDoubt, entry.Reason)
	assert.Equal(t, 1, entry.Count, "the innermost loop is nested in its own function")
	assert.Equal(t, 6, entry.Example.Line)
	assert.Contains(t, entry.Question, "A loop encloses the func literal the loop runs in")
}

func TestLoopInAFuncLiteralInsideALoopIsNoDoubtWithoutNestedLoop(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(loopInALiteralInsideALoop)}, withoutItem(config.ItemNestedLoop))

	_, ok := uncovered(res, config.ConstructNestedLoop)
	assert.False(t, ok)
}

func TestLoopInAFuncLiteralOutsideALoopIsNoDoubt(t *testing.T) {
	res := runGo(
		t,
		map[string]string{
			"app/a.go": pkg("func f(xs []int) {\n\tg := func() {\n\t\tfor range xs {\n\t\t}\n\t}\n\tg()\n}\n"),
		},
	)

	_, ok := uncovered(res, config.ConstructNestedLoop)
	assert.False(t, ok)
}

func TestLogicalOperatorsCountOncePerOperator(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(a, b, c bool, x, y int) bool {
	_ = x&y | x^y
	return a && b || !c
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemLogicalOperator: 2,
	})
}

func TestLoopInAFuncLiteralOfAPackageVarIsNotNestedAndNoDoubt(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg("var each = func(xs []int) {\n\tfor range xs {\n\t}\n}\n")})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemLoop:       1,
		config.ItemNestedLoop: 0,
	})
	_, ok := uncovered(res, config.ConstructNestedLoop)
	assert.False(t, ok)
}

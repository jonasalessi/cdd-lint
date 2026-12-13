package golang

import (
	"testing"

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

func TestLoopInAFuncLiteralInsideALoopIsNotNested(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f(xs []int) {
	for range xs {
		g := func() {
			for range xs {
			}
		}
		g()
	}
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemLoop:       2,
		config.ItemNestedLoop: 0,
	})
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

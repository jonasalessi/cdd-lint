package golang

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestFuncLiteralPassedToSortSliceIsOneFunctionArgument(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`import "sort"

func f(xs []int) {
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemFunctionArgument: 1,
	})
}

func TestGoAndDeferTargetsAreNotFunctionArguments(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func f() {
	go func() {}()
	defer func() {}()
}
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemFunctionArgument: 0,
	})
}

func TestProjectFunctionNamePassedAsArgumentCounts(t *testing.T) {
	res := runGo(t, map[string]string{
		"app/helper.go": pkg("func double(x int) int { return x * 2 }\n"),
		"app/a.go": pkg(
			"func apply(g func(int) int) int { return g(1) }\n\nfunc f() int { return apply(double) }\n",
		),
	})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemFunctionArgument: 1,
	})
}

func TestVariablePassedAsArgumentDoesNotCount(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`func apply(x int) int { return x }

func f(n int) int { return apply(n) }
`)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemFunctionArgument: 0,
	})
}

func TestMethodValueOfAKnownReceiverCounts(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`type S struct{}

func (s *S) handle() {}

func (s *S) Run(run func(func())) { run(s.handle) }
`)})

	requireCounts(t, unitNamed(t, res, "S"), map[config.ItemID]int{config.ItemFunctionArgument: 1})
}

// unknownReceiverMethodValue passes a selector that names a method of the
// package on a receiver whose type comes from a call.
const unknownReceiverMethodValue = `type S struct{}

func (s *S) handle() {}

func newS() *S { return &S{} }

func f(run func(func())) {
	s := newS()
	run(s.handle)
}
`

func TestSelectorOfAnUnknownReceiverNamingAMethodIsNoDoubtWithoutFunctionArgument(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(unknownReceiverMethodValue)},
		withoutItem(config.ItemFunctionArgument))

	_, ok := uncovered(res, config.ConstructFunctionArgument)
	assert.False(t, ok)
}

func TestSelectorOfAnUnknownReceiverNamingAMethodIsADoubt(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(unknownReceiverMethodValue)})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemFunctionArgument: 0,
	})
	entry, ok := uncovered(res, config.ConstructFunctionArgument)
	require.True(t, ok)
	assert.Equal(t, 1, entry.Count)
	assert.Contains(t, entry.Question, "is s.handle a method value?")
}

func TestFunctionInParenthesesOrInstantiatedIsAFunctionArgument(t *testing.T) {
	for name, body := range map[string]string{
		"func literal in parentheses":   "func f() { run((func() {})) }\n",
		"generic function instantiated": "func f() { run(identity[int]) }\n",
		"generic function of two types": "func f() { run(convert[int, string]) }\n",
	} {
		t.Run(name, func(t *testing.T) {
			count, doubted := argumentsIn(t, body)

			assert.Equal(t, 1, count)
			assert.False(t, doubted)
		})
	}
}

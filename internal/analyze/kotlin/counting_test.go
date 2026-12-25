package kotlin

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestIfElseIfElseIsThreeBranches(t *testing.T) {
	u := outside(t, "fun f(x: Int): Int {\n"+
		"    if (x > 1) { return 1 } else if (x > 0) { return 2 } else { return 3 }\n}\n")
	assert.Equal(t, 3, count(u, config.ItemConditionalBranch))
}

func TestIfExpressionIsTwoBranches(t *testing.T) {
	u := outside(t, "fun f(a: Boolean) = if (a) 1 else 2\n")
	assert.Equal(t, 2, count(u, config.ItemConditionalBranch))
}

func TestWhenWithTwoArmsAndElseIsThree(t *testing.T) {
	u := outside(t, "fun f(k: Int) = when (k) {\n    1, 2 -> 1\n    3 -> 2\n    else -> 0\n}\n")
	assert.Equal(t, 3, count(u, config.ItemSwitchCase))
}

func TestNestedForIsTwoLoopsAndOneNestedLoop(t *testing.T) {
	u := outside(t, "fun f(m: List<List<Int>>) {\n    for (r in m) { for (x in r) { } }\n    do { } while (false)\n}\n")
	assert.Equal(t, 3, count(u, config.ItemLoop))
	assert.Equal(t, 1, count(u, config.ItemNestedLoop))
}

func TestLoopInALambdaInsideALoopIsADoubtNotANestedLoop(t *testing.T) {
	res := measure(t, "fun f(n: Int) {\n    while (n > 0) { run { for (i in 1..n) { } } }\n}\n")
	u := unitNamed(t, res, inlinePath+" (outside types)")
	assert.Equal(t, 2, count(u, config.ItemLoop))
	assert.Equal(t, 0, count(u, config.ItemNestedLoop))
	require.Len(t, res.Doubts, 1)
	d := res.Doubts[0]
	assert.Equal(t, config.ConstructNestedLoop, d.Construct)
	assert.Equal(t, []int{2, 27}, []int{d.Line, d.Col}, "at the keyword of the loop in the lambda")
	assert.Empty(t, d.Counted)
	assert.Equal(t, config.ItemNestedLoop, d.Instead)
	assert.Contains(t, d.Question, "a loop encloses the lambda this loop runs in")
}

func TestLoopInAnAnonymousFunctionInsideALoopIsADoubt(t *testing.T) {
	res := measure(t, "fun f(xs: List<Int>) {\n    for (x in xs) { g(fun() { while (true) { } }) }\n}\n")
	require.Len(t, res.Doubts, 1)
	assert.Equal(t, config.ConstructNestedLoop, res.Doubts[0].Construct)
}

func TestLoopInALocalFunctionInsideALoopIsNoDoubt(t *testing.T) {
	res := measure(t, "fun f(xs: List<Int>) {\n    for (x in xs) { run { fun g() { while (true) { } } } }\n}\n")
	assert.Empty(t, res.Doubts)
}

func TestTryCatchFinallyIsThreeAndTryExpressionCounts(t *testing.T) {
	u := outside(
		t,
		"fun f() {\n    try { g() } catch (e: Exception) { } finally { }\n    val v = try { 1 } catch (e: Exception) { 2 }\n}\n",
	)
	assert.Equal(t, 5, count(u, config.ItemExceptionHandling))
}

func TestThrowIsSightedNotCounted(t *testing.T) {
	res := measure(t, "fun f(): Nothing = throw IllegalStateException()\n")
	assert.Equal(t, 0, count(unitNamed(t, res, inlinePath+" (outside types)"), config.ItemExceptionHandling))
	assert.Equal(t, 1, sighted(res, config.ConstructThrow))
}

func TestLogicalOperatorsCountPerOperator(t *testing.T) {
	u := outside(t, "fun f(a: Boolean, b: Boolean, c: Boolean) = a && b || !c\n")
	assert.Equal(t, 2, count(u, config.ItemLogicalOperator))
}

func TestSafeCallAndElvisAreOptionalChaining(t *testing.T) {
	res := measure(t, "fun f(s: String?) = s?.length ?: 0\n")
	u := unitNamed(t, res, inlinePath+" (outside types)")
	assert.Equal(t, 2, count(u, config.ItemOptionalChaining))
	assert.Equal(t, 0, count(u, config.ItemLogicalOperator))
	assert.Equal(t, 1, sighted(res, config.ConstructElvis))
	assert.Equal(t, 1, sighted(res, config.ConstructOptionalChain))
}

func TestTrailingLambdaIsOneFunctionArgument(t *testing.T) {
	u := outside(t, "fun f(xs: List<Int>) = xs.forEach { println(it) }\n")
	assert.Equal(t, 1, count(u, config.ItemFunctionArgument))
}

func TestCallableReferencesAndAnonymousFunctionsAreArguments(t *testing.T) {
	u := outside(
		t,
		"fun f(xs: List<String>) {\n    xs.map(::conv)\n    xs.map(String::trim)\n    xs.map(fun(s: String) = s)\n    xs.map({ it })\n}\n",
	)
	assert.Equal(t, 4, count(u, config.ItemFunctionArgument))
}

func TestClassLiteralIsNoFunctionArgument(t *testing.T) {
	u := outside(t, "fun f() = register(Foo::class)\n")
	assert.Equal(t, 0, count(u, config.ItemFunctionArgument))
}

func TestStoredLambdaIsNoFunctionArgument(t *testing.T) {
	u := outside(t, "val f = { x: Int -> x }\n")
	assert.Equal(t, 0, count(u, config.ItemFunctionArgument))
}

func TestHigherOrderCallWithoutAFunctionIsSighted(t *testing.T) {
	res := measure(t, "fun f(xs: List<Int>, p: (Int) -> Boolean) = xs.filter(p)\n")
	assert.Equal(t, 1, sighted(res, config.ConstructHigherOrderIteration))
}

func TestSupertypesAreSighted(t *testing.T) {
	res := measure(
		t,
		"class A : Base(), I, J by d\ninterface K : I\nval o = object : Runnable {\n    override fun run() {}\n}\n",
	)
	assert.Equal(t, 1, sighted(res, config.ConstructExtendsClass))
	assert.Equal(t, 2, sighted(res, config.ConstructImplements))
	assert.Equal(t, 1, sighted(res, config.ConstructInterfaceExtends))
	assert.Equal(t, 1, sighted(res, config.ConstructAnonymousClass))
}

func TestBareSupertypeOfAnObjectIsSightedAsImplements(t *testing.T) {
	res := measure(t, "object Registry : Port\n")
	assert.Equal(t, 1, sighted(res, config.ConstructImplements))
	assert.Equal(t, 0, sighted(res, config.ConstructExtendsClass))
}

func TestParenthesizedSupertypeIsSightedWithNoNameToResolve(t *testing.T) {
	res := measure(t, "class Outer {\n    open class Base\n    class Child : (Base)()\n}\n")
	assert.Equal(t, 1, sighted(res, config.ConstructExtendsClass))
	assert.Equal(t, 0, count(unitNamed(t, res, "Outer"), config.ItemInheritance))
}

func TestBareSupertypeThatIsAClassOfTheUnitIsInheritance(t *testing.T) {
	res := measure(t, "class Outer {\n    open class Base\n    interface Port\n"+
		"    class Impl : Base, Port {\n        constructor() : super()\n    }\n}\n")
	assert.Equal(t, 1, count(unitNamed(t, res, "Outer"), config.ItemInheritance))
	assert.Equal(t, 1, sighted(res, config.ConstructExtendsClass))
	assert.Equal(t, 1, sighted(res, config.ConstructImplements))
}

func TestLocalVariablesKeepTheirRule(t *testing.T) {
	u := unitNamed(
		t,
		measure(
			t,
			"class A(val a: Int, b: Int) {\n    val c = 1\n    fun f() {\n        val d = 2\n        for ((k, v) in m) { }\n    }\n}\n",
		),
		"A",
	)
	assert.Equal(t, 4, count(u, config.ItemLocalVariable), "a val parameter, a member, a local and a for binding")
}

func TestInterfacePropertyWithoutAValueIsAShapeNotAVariable(t *testing.T) {
	res := measure(
		t,
		"interface Shape {\n    val name: String\n    var label: String\n        @Deprecated(\"old\") set\n"+
			"    val area: Int get() = 1\n    val cached by lazy { 1 }\n}\n",
	)
	assert.Equal(t, 2, count(unitNamed(t, res, "Shape"), config.ItemLocalVariable), "the getter body and the delegate")
}

func TestLoopOfATopLevelPropertyIsNotNested(t *testing.T) {
	res := measure(t, "val total = run {\n    for (x in xs) { }\n}\n")
	u := unitNamed(t, res, inlinePath+" (outside types)")
	assert.Equal(t, 1, count(u, config.ItemLoop))
	assert.Equal(t, 0, count(u, config.ItemNestedLoop))
	assert.Empty(t, res.Doubts)
}

func TestTrailingLambdaAfterValueArgumentsCoversItsHigherOrderCall(t *testing.T) {
	res := measure(t, "fun f(xs: List<Int>) {\n    repeat(3) { }\n    xs.fold(0) { acc, x -> acc + x }\n}\n")
	assert.Equal(t, 2, count(unitNamed(t, res, inlinePath+" (outside types)"), config.ItemFunctionArgument))
	assert.Equal(t, 0, sighted(res, config.ConstructHigherOrderIteration))
}

func TestCallWithoutArgumentsIsNoHigherOrderIteration(t *testing.T) {
	res := measure(t, "fun f(xs: List<Int>) = xs.firstOrNull()\n")
	assert.Equal(t, 0, sighted(res, config.ConstructHigherOrderIteration))
}

func TestCommentAmongTheArgumentsOfAHigherOrderCallIsNoArgument(t *testing.T) {
	res := measure(t, "fun f(xs: List<Int>, t: (Int) -> Int) = xs.map(/* each */ t)\n")
	assert.Equal(t, 0, count(unitNamed(t, res, inlinePath+" (outside types)"), config.ItemFunctionArgument))
	assert.Equal(t, 1, sighted(res, config.ConstructHigherOrderIteration))
}

func TestCommentInEmptyArgumentListIsNoHigherOrderIteration(t *testing.T) {
	res := measure(t, "fun f(xs: List<Int>) = xs.first(/* c */)\n")
	assert.Equal(t, 0, sighted(res, config.ConstructHigherOrderIteration))
}

func TestCommentBeforeElseBodyReportsElseAtKeyword(t *testing.T) {
	u := outside(t, "fun f(a: Boolean) { if (a) { } else /* c */ { } }\n")
	var branches []analyze.Occurrence
	for _, o := range u.Occurrences {
		if o.Item == config.ItemConditionalBranch {
			branches = append(branches, o)
		}
	}
	require.Len(t, branches, 2)
	elseOcc := branches[1]
	assert.Equal(t, []int{1, 32, 1, 36}, []int{elseOcc.Line, elseOcc.Col, elseOcc.EndLine, elseOcc.EndCol})
}

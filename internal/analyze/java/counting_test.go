package java

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestIfElseIfElseIsThreeBranches(t *testing.T) {
	u := inClass(t, "int f(int x) { if (x > 1) { return 1; } else if (x > 0) { return 2; } else { return 3; } }")
	assert.Equal(t, 3, count(u, config.ItemConditionalBranch))
}

func TestStackedCaseLabelsAndDefaultAreThree(t *testing.T) {
	u := inClass(t, "int f(int k) { switch (k) { case 1: case 2: return 1; default: return 0; } }")
	assert.Equal(t, 3, count(u, config.ItemSwitchCase))
}

func TestArrowCaseListAndDefaultAreTwo(t *testing.T) {
	u := inClass(t, "int f(int k) { return switch (k) { case 1, 2 -> 1; default -> 0; }; }")
	assert.Equal(t, 2, count(u, config.ItemSwitchCase))
}

func TestCaseGuardIsSightedNotCounted(t *testing.T) {
	res := measure(t, "class Sample { int f(Object o) {\n"+
		"return switch (o) { case String s when s.isEmpty() -> 1; default -> 0; }; } }")
	assert.Equal(t, 2, count(unitNamed(t, res, "Sample"), config.ItemSwitchCase))
	assert.Equal(t, 1, sighted(res, config.ConstructCaseGuard))
}

func TestTernaryIsOneConditionalExpression(t *testing.T) {
	u := inClass(t, "int f(boolean a) { return a ? 1 : 2; }")
	assert.Equal(t, 1, count(u, config.ItemConditionalExpression))
	assert.Equal(t, 0, count(u, config.ItemConditionalBranch))
}

func TestNestedForIsTwoLoopsAndOneNestedLoop(t *testing.T) {
	u := inClass(t, "void f(int[][] m) { for (int[] r : m) { for (int x : r) { } } }")
	assert.Equal(t, 2, count(u, config.ItemLoop))
	assert.Equal(t, 1, count(u, config.ItemNestedLoop))
}

func TestLoopInALambdaInsideALoopIsADoubtNotANestedLoop(t *testing.T) {
	res := measure(t, "class Sample {\nvoid f(int n) { while (n > 0) { Runnable r = () -> { for (;;) { } }; } }\n}\n")
	u := unitNamed(t, res, "Sample")
	assert.Equal(t, 2, count(u, config.ItemLoop))
	assert.Equal(t, 0, count(u, config.ItemNestedLoop))
	require.Len(t, res.Doubts, 1)
	d := res.Doubts[0]
	assert.Equal(t, config.ConstructNestedLoop, d.Construct)
	assert.Equal(t, []int{2, 54}, []int{d.Line, d.Col}, "at the keyword of the loop in the lambda")
	assert.Empty(t, d.Counted)
	assert.Equal(t, config.ItemNestedLoop, d.Instead)
	assert.Contains(t, d.Question, "a loop encloses the lambda this loop runs in")
}

func TestLoopNestedInsideTheLambdaItselfIsANestedLoop(t *testing.T) {
	res := measure(t, "class Sample { Runnable r = () -> { for (;;) { while (true) { } } }; }")
	assert.Equal(t, 1, count(unitNamed(t, res, "Sample"), config.ItemNestedLoop))
	assert.Empty(t, res.Doubts)
}

func TestLoopInAnAnonymousClassInsideALoopIsNoDoubt(t *testing.T) {
	res := measure(t, "class Sample { void f() { for (;;) { new Thread() { public void run() { for (;;) { } } }; } } }")
	assert.Equal(t, 0, count(unitNamed(t, res, "Sample"), config.ItemNestedLoop))
	assert.Empty(t, res.Doubts)
}

func TestLoopOfATopLevelLambdaIsNotNested(t *testing.T) {
	res := measure(t, "Runnable r = () -> { for (;;) { } };\n")
	u := unitNamed(t, res, inlinePath+" (outside types)")
	assert.Equal(t, 1, count(u, config.ItemLoop))
	assert.Equal(t, 0, count(u, config.ItemNestedLoop))
	assert.Empty(t, res.Doubts)
}

func TestStreamCallIsNoLoop(t *testing.T) {
	res := measure(t, "class Sample { void f(java.util.List<String> xs) { xs.forEach(h); } }")
	assert.Equal(t, 0, count(unitNamed(t, res, "Sample"), config.ItemLoop))
	assert.Equal(t, 1, sighted(res, config.ConstructHigherOrderIteration), "no function argument covers it")
}

func TestStreamCallWithoutArgumentsIsNoHigherOrderIteration(t *testing.T) {
	res := measure(t, "class Sample { Object f(java.util.List<String> xs) { return xs.stream().sorted(); } }")
	assert.Equal(t, 0, sighted(res, config.ConstructHigherOrderIteration))
}

func TestLogicalOperatorsCountPerOperator(t *testing.T) {
	u := inClass(t, "boolean f(boolean a, boolean b, boolean c) { return a && b || !c & a; }")
	assert.Equal(t, 2, count(u, config.ItemLogicalOperator))
}

func TestTryCatchFinallyIsThree(t *testing.T) {
	u := inClass(t, "void f() { try { g(); } catch (RuntimeException e) { } finally { } }")
	assert.Equal(t, 3, count(u, config.ItemExceptionHandling))
}

func TestMultiCatchAndResourcesCountAsBlocks(t *testing.T) {
	u := inClass(t, "void f() { try (var r = open()) { } catch (A | B e) { throw new X(e); } }")
	assert.Equal(t, 2, count(u, config.ItemExceptionHandling), "try with resources plus one multi-catch")
}

func TestThrowAndThrowsAreSightedNotCounted(t *testing.T) {
	res := measure(t, "class Sample { void f() throws Exception { throw new Exception(); } }")
	assert.Equal(t, 0, count(unitNamed(t, res, "Sample"), config.ItemExceptionHandling))
	assert.Equal(t, 2, sighted(res, config.ConstructThrow))
}

func TestMethodReferenceArgumentIsOneFunctionArgument(t *testing.T) {
	u := inClass(t, "void f(java.util.List<String> xs) { xs.forEach(System.out::println); }")
	assert.Equal(t, 1, count(u, config.ItemFunctionArgument))
}

func TestLambdaAndAnonymousClassArgumentsCount(t *testing.T) {
	u := inClass(t, "void f(Executor e, java.util.List<String> xs) {\n"+
		"xs.removeIf(x -> x.isEmpty());\ne.execute(new Runnable() { public void run() { } }); }")
	assert.Equal(t, 2, count(u, config.ItemFunctionArgument))
}

func TestParenthesizedAndCastFunctionArgumentsCount(t *testing.T) {
	u := inClass(t, "void f() { run((Runnable) () -> { }); run((() -> { })); run(((Runnable) (Sample::g))); }")
	assert.Equal(t, 3, count(u, config.ItemFunctionArgument))
}

func TestCastValueArgumentIsNoFunctionArgument(t *testing.T) {
	res := measure(
		t,
		"class Sample { void f(java.util.List<Object> xs, Object p) { xs.removeIf((java.util.function.Predicate<Object>) p); } }",
	)
	assert.Equal(t, 0, count(unitNamed(t, res, "Sample"), config.ItemFunctionArgument))
	assert.Equal(t, 1, sighted(res, config.ConstructHigherOrderIteration))
}

func TestCastLambdaCoversItsHigherOrderCall(t *testing.T) {
	res := measure(
		t,
		"class Sample { void f(java.util.List<Object> xs) { xs.removeIf((java.util.function.Predicate<Object>) x -> true); } }",
	)
	assert.Equal(t, 0, sighted(res, config.ConstructHigherOrderIteration))
}

func TestReturnedAnonymousClassIsNeitherInheritanceNorArgument(t *testing.T) {
	res := measure(t, "class Sample { Runnable keep() { return new Runnable() { public void run() { } }; } }")
	u := unitNamed(t, res, "Sample")
	assert.Equal(t, 0, count(u, config.ItemInheritance))
	assert.Equal(t, 0, count(u, config.ItemFunctionArgument))
	assert.Equal(t, 1, sighted(res, config.ConstructAnonymousClass))
}

func TestStoredLambdaIsNoFunctionArgument(t *testing.T) {
	u := inClass(t, "Runnable r = () -> { };")
	assert.Equal(t, 0, count(u, config.ItemFunctionArgument))
}

func TestImplementsAndInterfaceExtendsAreSightedNotInheritance(t *testing.T) {
	res := measure(t, "class Sample implements A, B { }\ninterface I extends J { }\n")
	assert.Equal(t, 0, count(unitNamed(t, res, "Sample"), config.ItemInheritance))
	assert.Equal(t, 2, sighted(res, config.ConstructImplements))
	assert.Equal(t, 1, sighted(res, config.ConstructInterfaceExtends))
}

func TestExtendingAClassOfTheSameUnitIsInheritance(t *testing.T) {
	for _, parent := range []string{"Base", "Base<String>", "Outer.Base"} {
		t.Run(parent, func(t *testing.T) {
			src := "class Outer {\n static class Base<T> { }\n static class Child extends " + parent + " { }\n}\n"
			res := measure(t, src)
			assert.Equal(t, 1, count(unitNamed(t, res, "Outer"), config.ItemInheritance))
			assert.Equal(t, 1, sighted(res, config.ConstructExtendsClass))
		})
	}
}

func TestLocalVariablesKeepTheirRule(t *testing.T) {
	u := inClass(t, "int a, b;\nvoid f(int p) { int c = 1; for (int x : xs) { } try (var r = open()) { } }")
	assert.Equal(t, 5, count(u, config.ItemLocalVariable), "two fields, a local, a for-each binding, a resource")
}

func TestCommentAfterExtendsCountsAsInheritance(t *testing.T) {
	res := measure(t, "class Outer {\n static class Base {}\n static class Child extends /* c */ Base {}\n}\n")
	assert.Equal(t, 1, count(unitNamed(t, res, "Outer"), config.ItemInheritance))
	assert.Equal(t, 1, sighted(res, config.ConstructExtendsClass))
}

func TestCommentInImplementsListIsNotSighted(t *testing.T) {
	res := measure(t, "class Sample implements I, /* c */ J {}\n")
	assert.Equal(t, 2, sighted(res, config.ConstructImplements))
}

func TestCommentBeforeElseBodyReportsElseAtKeyword(t *testing.T) {
	u := inClass(t, "void f(boolean a) { if (a) { } else /* c */ { } }")
	require.Len(t, u.Occurrences, 2)
	elseOcc := u.Occurrences[1]
	assert.Equal(t, config.ItemConditionalBranch, elseOcc.Item)
	assert.Equal(t, []int{2, 32, 2, 36}, []int{elseOcc.Line, elseOcc.Col, elseOcc.EndLine, elseOcc.EndCol})
}

func TestCommentInEmptyArgumentListIsNoHigherOrderIteration(t *testing.T) {
	res := measure(t, "class Sample { Object f(java.util.List<String> xs) { return xs.stream().sorted(/* c */); } }")
	assert.Equal(t, 0, sighted(res, config.ConstructHigherOrderIteration))
}

package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestIfElseIsTwo(t *testing.T) {
	u := measureFile(t, "export function f(a: boolean) { if (a) { return 1; } else { return 2; } }\n")
	assert.Equal(t, 2, count(u, config.ItemConditionalBranch))
}

func TestIfElseIfElseIsThree(t *testing.T) {
	u := measureFile(
		t,
		"export function f(a: number) { if (a > 1) { return 1; } else if (a > 0) { return 2; } else { return 3; } }\n",
	)
	assert.Equal(t, 3, count(u, config.ItemConditionalBranch))
}

func TestSwitchCountsStackedCasesAndDefault(t *testing.T) {
	u := measureFile(t, `export function f(k: string) {
  switch (k) { case "a": case "b": return 1; case "c": return 2; default: return 3; }
}
`)
	assert.Equal(t, 4, count(u, config.ItemSwitchCase))
	assert.Equal(t, 0, count(u, config.ItemConditionalBranch))
}

func TestTernaryInsideJSXIsAConditionalExpression(t *testing.T) {
	r := measure(t, config.UnitFile, map[string]string{
		"src/c.tsx": "export const C = (p: { a: boolean }) => <div>{p.a ? <b /> : <i />}</div>;\n",
	})
	u := r.unit(t, "src/c.tsx")
	assert.Equal(t, 1, count(u, config.ItemConditionalExpression))
	assert.Equal(t, 0, count(u, config.ItemConditionalBranch))
}

func TestCommentsAndStringsDoNotCountButSubstitutionsDo(t *testing.T) {
	u := measureFile(t, "// if (a) { } else { }\nexport const s = \"if (a && b) { }\";\n"+
		"export const t = (a: boolean) => `x ${a ? 1 : 2}`;\n")
	assert.Equal(t, 0, count(u, config.ItemConditionalBranch))
	assert.Equal(t, 0, count(u, config.ItemLogicalOperator))
	assert.Equal(t, 1, count(u, config.ItemConditionalExpression))
}

func TestCommentBetweenElseAndIfDoesNotCountElseSeparately(t *testing.T) {
	cases := map[string]string{
		"block comment": "export function f(a: boolean, b: boolean) {\n" +
			"  if (a) { return 1; } else /* c */ if (b) { return 2; }\n}\n",
		"line comment": "export function f(a: boolean, b: boolean) {\n" +
			"  if (a) { return 1; } else // c\n  if (b) { return 2; }\n}\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			u := measureFile(t, src)
			assert.Equal(t, 2, count(u, config.ItemConditionalBranch))
		})
	}
}

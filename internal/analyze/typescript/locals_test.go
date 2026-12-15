package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// planCoupling measures, beside the models, a function whose body runs decl
// and then names Plan, and returns the coupling of its unit.
func planCoupling(t *testing.T, decl string) int {
	t.Helper()
	u := couplingOf(t, "import { Plan } from \"./models/order\";\n"+
		"export function f(o: { p: number }, xs: number[]) { "+decl+" return Plan; }\n")
	return count(u, config.ItemContextualCoupling)
}

func TestDestructuredLocalHidesTheImportItIsNamedAfter(t *testing.T) {
	cases := []struct {
		decl     string
		coupling int
	}{
		{"const other = o;", 1},
		{"const { Plan } = { Plan: o.p };", 0},
		{"const { p: Plan } = o;", 0},
		{"const { Plan = 1 } = { Plan: o.p };", 0},
		{"const [Plan] = xs;", 0},
		{"const [first, ...Plan] = xs;", 0},
		{"const [Plan = 0] = xs;", 0},
	}
	for _, c := range cases {
		assert.Equal(t, c.coupling, planCoupling(t, c.decl), c.decl)
	}
}

func TestTypeParameterHidesTheTypeItIsNamedAfter(t *testing.T) {
	u := couplingOf(t, "import { Order } from \"./models/order\";\n"+
		"export function f<Order>(o: Order): Order { return o; }\n")
	assert.Equal(t, 0, count(u, config.ItemContextualCoupling))
}

func TestTypeOfAThisParameterCouples(t *testing.T) {
	u := couplingOf(t, "import { Order } from \"./models/order\";\nexport function f(this: Order) { return this; }\n")
	assert.Equal(t, 1, count(u, config.ItemContextualCoupling))
}

func TestForOfWithoutADeclarationIsNoLocalVariable(t *testing.T) {
	u := measureFile(t, "export function f(xs: number[]) {\n  let x = 0;\n  for (x of xs) {}\n"+
		"  for (const y of xs) { void y; }\n  return x;\n}\n")
	assert.Equal(t, 2, count(u, config.ItemLocalVariable), "x and y")
}

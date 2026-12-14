package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestExportAssignmentIsCode(t *testing.T) {
	u := measureFile(t, "export = (n: number) => (n > 0 ? n : -n);\nexport as namespace Abs;\n")
	assert.Equal(t, 1, count(u, config.ItemConditionalExpression))
}

func TestDefaultExportedClassExpressionAndArrowResolve(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/money.ts":   "export default class { amount = 0; }\n",
		"src/handler.ts": "export default (x: number) => x;\n",
		"src/a.ts": "import Money from \"./money\";\nimport handle from \"./handler\";\n" +
			"export function f(m: Money, xs: number[]) { return xs.map(handle).length + m.amount; }\n",
	})
	u := r.unit(t, outsideTypes("src/a.ts"))
	assert.Equal(t, 1, count(u, config.ItemContextualCoupling), "the class")
	assert.Equal(t, 1, count(u, config.ItemFunctionArgument), "the arrow")
}

func TestDefaultExportOfADeclarationTheCompilerRejectsStillResolves(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/legacy.ts": "export default declare class Legacy {}\n",
		"src/limit.ts":  "export default const LIMIT = 3;\n",
		"src/a.ts": "import Legacy from \"./legacy\";\nimport LIMIT from \"./limit\";\n" +
			"export function f(l: Legacy) { return [l, LIMIT]; }\n",
	})
	assert.Equal(t, 1, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling), "Legacy")
	_, doubted := r.uncovered(config.ConstructUnresolvedImport)
	assert.False(t, doubted)
}

func TestExportListOfAnImportOrAnAliasResolves(t *testing.T) {
	r := measure(t, config.UnitType, withModels(map[string]string{
		"src/barrel.ts": "import { Order } from \"./models/order\";\nclass Money {}\n" +
			"export {\n  // the public names\n  Order,\n  Money as Cash,\n};\n",
		"src/wallet.ts": "class Wallet {}\nexport default Wallet;\n",
		"src/a.ts": "import { Order, Cash } from \"./barrel\";\nimport Wallet from \"./wallet\";\n" +
			"export function f(o: Order, c: Cash, w: Wallet) { return [o, c, w]; }\n",
	}))
	assert.Equal(t, 3, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling))
	_, doubted := r.uncovered(config.ConstructUnresolvedImport)
	assert.False(t, doubted)
}

func TestCycleOfBarrelsIsAnUnresolvedImport(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/a.ts": "export * from \"./b\";\n",
		"src/b.ts": "export * from \"./a\";\n",
		"src/c.ts": "import { Ghost } from \"./a\";\nexport function f(g: Ghost) { return g; }\n",
	})
	doubt, ok := r.uncovered(config.ConstructUnresolvedImport)
	require.True(t, ok)
	assert.Equal(t, analyze.ReasonDoubt, doubt.Reason)
	assert.Equal(t, 1, doubt.Count)
}

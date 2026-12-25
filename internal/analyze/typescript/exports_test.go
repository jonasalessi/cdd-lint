package typescript

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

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

func TestCommentInNamespaceReexportAndAmbientDeclarationResolves(t *testing.T) {
	r := measure(t, config.UnitType, withModels(map[string]string{
		"src/barrel.ts":  "export * as /* c */ ns from \"./models/order\";\n",
		"src/ambient.ts": "export declare /* c */ class Amb {}\n",
		"src/a.ts": "import { ns } from \"./barrel\";\nimport { Amb } from \"./ambient\";\n" +
			"export function f(o: ns.Order, a: Amb) { return [o, a]; }\n",
	}))
	assert.Equal(t, 2, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling))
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

func TestBarrelThatReexportsItselfResolvesQuickly(t *testing.T) {
	barrel := strings.Repeat("export * from \"./barrel\";\n", 10) + "export * from \"./models/order\";\n"
	r := measureWithin(t, 10*time.Second, withModels(map[string]string{
		"src/barrel.ts": barrel,
		"src/a.ts":      "import { Order, Ghost } from \"./barrel\";\nexport function f(o: Order, g: Ghost) { return [o, g]; }\n",
	}))
	assert.Equal(t, 1, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling), "Order")
	doubt, ok := r.uncovered(config.ConstructUnresolvedImport)
	require.True(t, ok)
	assert.Equal(t, 1, doubt.Count, "Ghost")
}

func TestNameInsideACycleOfBarrelsResolvesFromEveryBarrel(t *testing.T) {
	r := measure(t, config.UnitType, withModels(map[string]string{
		"src/a.ts": "export * from \"./b\";\nexport * from \"./models/order\";\n",
		"src/b.ts": "export * from \"./a\";\n",
		"src/c.ts": "import { Order } from \"./a\";\nimport { Order as Same } from \"./b\";\n" +
			"export function f(o: Order, s: Same) { return [o, s]; }\n",
	}))
	assert.True(t, r.hasUnit(outsideTypes("src/c.ts")))
	_, doubted := r.uncovered(config.ConstructUnresolvedImport)
	assert.False(t, doubted)
}

func TestReexportMeshStopsAtTheStepCap(t *testing.T) {
	r := measure(t, config.UnitType, reexportMesh(320))
	_, doubted := r.uncovered(config.ConstructUnresolvedImport)
	assert.True(t, doubted, "Order is past the cap")
	assert.Zero(t, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling))
}

func TestReexportMeshBelowTheStepCapResolves(t *testing.T) {
	r := measure(t, config.UnitType, reexportMesh(300))
	_, doubted := r.uncovered(config.ConstructUnresolvedImport)
	assert.False(t, doubted)
	assert.Equal(t, 1, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling), "Order")
}

func TestNameOutsideTheProjectSpendsAStep(t *testing.T) {
	r := &exportResolver{memo: newExportMemo(t.Context(), 1)}
	lib := location{spec: "lib", origin: originThirdParty}
	assert.Equal(t, symExternal, r.symbolIn(lib, "Order").kind)
	assert.Equal(t, symUnresolved, r.symbolIn(lib, "Order").kind)
}

// reexportMesh is a barrel over width hubs, each of which re-exports every
// one of width leaves; the last hub declares Order. Looking Order up
// through the barrel visits few names but makes width*width lookups, most
// of them memo hits.
func reexportMesh(width int) map[string]string {
	var hub strings.Builder
	for i := range width {
		fmt.Fprintf(&hub, "export * from \"../leaf/l%d\";\n", i)
	}
	files := map[string]string{
		"src/a.ts": "import { Order } from \"./barrel\";\nexport function f(o: Order) { return o; }\n",
	}
	var barrel strings.Builder
	for i := range width {
		fmt.Fprintf(&barrel, "export * from \"./hub/h%d\";\n", i)
		files[fmt.Sprintf("src/hub/h%d.ts", i)] = hub.String()
		files[fmt.Sprintf("src/leaf/l%d.ts", i)] = "export const unused = 0;\n"
	}
	files["src/hub/h"+strconv.Itoa(width-1)+".ts"] = hub.String() + "export class Order {}\n"
	files["src/barrel.ts"] = barrel.String()
	return files
}

// measureWithin is measure in type mode that fails the test when the run
// takes longer than limit.
func measureWithin(t *testing.T, limit time.Duration, files map[string]string) run {
	t.Helper()
	done := make(chan run, 1)
	go func() { done <- measure(t, config.UnitType, files) }()
	select {
	case r := <-done:
		return r
	case <-time.After(limit):
		t.Fatalf("the run took longer than %s", limit)
		return run{}
	}
}

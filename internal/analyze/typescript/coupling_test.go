package typescript

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// models is a project module with a type, an enum, a function and a
// constant, behind a barrel.
var models = map[string]string{
	"src/models/order.ts": "export class Order { id = \"\"; }\nexport enum Plan { Gold, Silver }\n" +
		"export function makeOrder(): Order { return new Order(); }\nexport const LIMIT = 3;\n",
	"src/models/index.ts": "export * from \"./order\";\n",
}

// withModels adds models to files.
func withModels(files map[string]string) map[string]string {
	maps.Copy(files, models)
	return files
}

// couplingOf measures src/a.ts beside the models in type mode and returns
// its outside-types unit.
func couplingOf(t *testing.T, src string) analyze.UnitReport {
	t.Helper()
	return measure(t, config.UnitType, withModels(map[string]string{"src/a.ts": src})).unit(t, outsideTypes("src/a.ts"))
}

func TestImportedTypeUsedTwiceIsOneKey(t *testing.T) {
	u := couplingOf(
		t,
		"import { Order } from \"./models/order\";\n\nexport function pick(a: Order, b: Order): Order { return a.id ? a : b; }\n",
	)
	assert.Equal(t, 1, count(u, config.ItemContextualCoupling))
	refs := occurrencesOf(u, config.ItemContextualCoupling)
	require.Len(t, refs, 1)
	assert.Equal(t, 3, refs[0].Line, "the first reference, not the import line")
}

func TestImportedFunctionsAndConstantsAreNotCoupling(t *testing.T) {
	u := couplingOf(
		t,
		"import { makeOrder, LIMIT } from \"./models/order\";\nexport function f() { return makeOrder().id.length + LIMIT; }\n",
	)
	assert.Equal(t, 0, count(u, config.ItemContextualCoupling))
}

func TestTypeThroughABarrelResolves(t *testing.T) {
	u := couplingOf(t, "import { Order } from \"./models\";\nexport function f(o: Order) { return o; }\n")
	assert.Equal(t, 1, count(u, config.ItemContextualCoupling))
}

func TestTypeThroughATSConfigPathResolves(t *testing.T) {
	u := couplingOf(t, "import { Order } from \"@app/models/order\";\nexport function f(o: Order) { return o; }\n")
	assert.Equal(t, 1, count(u, config.ItemContextualCoupling))
}

func TestNamespaceImportMemberIsTheType(t *testing.T) {
	u := couplingOf(
		t,
		"import * as m from \"./models/order\";\nexport function f(o: m.Order) { return new m.Order() ?? o; }\n",
	)
	assert.Equal(t, 1, count(u, config.ItemContextualCoupling))
}

func TestEnumMemberAccessNamesTheEnum(t *testing.T) {
	u := couplingOf(t, "import { Plan } from \"./models/order\";\nexport const gold = () => Plan.Gold;\n")
	assert.Equal(t, 1, count(u, config.ItemContextualCoupling))
}

func TestShadowedNameIsNotTheType(t *testing.T) {
	u := couplingOf(t, "import { Order } from \"./models/order\";\nvoid Order;\n"+
		"export function f() { const n = Order; const Order = 1; return Order + n; }\n")
	refs := occurrencesOf(u, config.ItemContextualCoupling)
	require.Len(t, refs, 1)
	assert.Equal(t, 2, refs[0].Line, "a local declared later still hides the import")
}

func TestParameterNamedLikeATypeHidesOnlyTheValue(t *testing.T) {
	u := couplingOf(
		t,
		"import { Order } from \"./models/order\";\nexport function f(Order: number): Order[] { return [] }\n",
	)
	assert.Equal(t, 1, count(u, config.ItemContextualCoupling), "the return type still names Order")
}

func TestSameFileTypesDependOnTheUnitMode(t *testing.T) {
	files := map[string]string{"src/a.ts": "export class Money {}\nexport class Order { total?: Money; }\n"}
	assert.Equal(t, 1, count(measure(t, config.UnitType, files).unit(t, "Order"), config.ItemContextualCoupling))
	assert.Equal(t, 0, count(measure(t, config.UnitFile, files).unit(t, "src/a.ts"), config.ItemContextualCoupling))
}

func TestUnitDoesNotCoupleToItself(t *testing.T) {
	r := measure(
		t,
		config.UnitType,
		map[string]string{"src/a.ts": "export class Node { next?: Node; static of(): Node { return new Node(); } }\n"},
	)
	assert.Equal(t, 0, count(r.unit(t, "Node"), config.ItemContextualCoupling))
}

func TestThirdPartyAndBuiltinNamesFeedOnlyTheOptionalItems(t *testing.T) {
	u := measureFile(t, "import { Disposable } from \"vscode\";\nimport { readFile } from \"node:fs\";\n"+
		"export function f(d: Disposable, e: Disposable) { return [d, e, readFile]; }\n")
	assert.Equal(t, 0, count(u, config.ItemContextualCoupling))
	assert.Equal(t, 1, count(u, config.ItemFrameworkCoupling))
	assert.Equal(t, 1, count(u, config.ItemStdlibCoupling))
}

func TestUnresolvableRelativeImportIsADoubt(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/a.ts": "import { Ghost } from \"./missing\";\nimport styles from \"./a.css\";\nexport function f(g: Ghost) { return [g, styles]; }\n",
	})
	assert.Equal(t, 0, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling))
	doubt, ok := r.uncovered(config.ConstructUnresolvedImport)
	require.True(t, ok)
	assert.Equal(t, analyze.ReasonDoubt, doubt.Reason)
	assert.Equal(t, 1, doubt.Count, "a stylesheet is not code")
}

func TestAliasedReexportAndDefaultExportResolve(t *testing.T) {
	r := measure(t, config.UnitType, withModels(map[string]string{
		"src/barrel.ts": "export { Order as Ticket } from \"./models/order\";\n",
		"src/money.ts":  "export default class Money {}\n",
		"src/a.ts": "import { Ticket } from \"./barrel.js\";\nimport Cash from \"./money\";\n" +
			"export function f(t: Ticket, c: Cash) { return [t, c]; }\n",
	}))
	assert.Equal(t, 2, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling))
	_, doubted := r.uncovered(config.ConstructUnresolvedImport)
	assert.False(t, doubted)
}

func TestClassImportedByDefaultAndByNameIsOneKey(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/money.ts": "export default class Money {}\nexport { Money };\n",
		"src/a.ts": "import Cash from \"./money\";\nimport { Money } from \"./money\";\n" +
			"export function f(c: Cash, d: Money) { return [c, d]; }\n",
	})
	assert.Equal(t, 1, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling))
}

func TestDefaultExportOfAnImportResolvesToItsDeclaration(t *testing.T) {
	r := measure(t, config.UnitType, withModels(map[string]string{
		"src/barrel.ts": "import { Order } from \"./models/order\";\nexport default Order;\n",
		"src/a.ts": "import Ticket from \"./barrel\";\nimport { Order } from \"./models\";\n" +
			"export function f(t: Ticket, o: Order) { return [t, o]; }\n",
	}))
	assert.Equal(t, 1, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling), "one type")
	_, doubted := r.uncovered(config.ConstructUnresolvedImport)
	assert.False(t, doubted)
}

func TestMemberOfANamespaceReexportIsTheType(t *testing.T) {
	u := couplingOf(t, "import { models } from \"./barrel\";\n"+
		"export function f(o: models.Order) { return models.Plan.Gold ?? o; }\n",
	)
	assert.Equal(t, 0, count(u, config.ItemContextualCoupling), "without the barrel, models is unresolved")
	r := measure(t, config.UnitType, withModels(map[string]string{
		"src/barrel.ts": "export * as models from \"./models/order\";\n",
		"src/a.ts": "import { models } from \"./barrel\";\n" +
			"export function f(o: models.Order) { return models.Plan.Gold ?? o; }\n",
	}))
	assert.Equal(t, 2, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling), "Order and Plan")
}

func TestMemberOfANamedImportNamesOnlyTheImport(t *testing.T) {
	u := couplingOf(t, "import { Plan, makeOrder } from \"./models/order\";\n"+
		"export const f = () => [Plan.Gold, makeOrder.name];\n")
	refs := occurrencesOf(u, config.ItemContextualCoupling)
	require.Len(t, refs, 1, "Plan, and not makeOrder")
	assert.Equal(t, len("Plan"), refs[0].EndCol-refs[0].Col, "the reference is Plan, not Plan.Gold")
}

func TestProjectStarExportWinsOverAThirdPartyOne(t *testing.T) {
	for _, barrel := range []string{
		"export * from \"lodash\";\nexport * from \"./models/order\";\n",
		"export * from \"./models/order\";\nexport * from \"lodash\";\n",
	} {
		r := measure(t, config.UnitType, withModels(map[string]string{
			"src/barrel.ts": barrel,
			"src/a.ts":      "import { Order, chunk } from \"./barrel\";\nexport function f(o: Order) { return chunk([o]); }\n",
		}))
		u := r.unit(t, outsideTypes("src/a.ts"))
		assert.Equal(t, 1, count(u, config.ItemContextualCoupling), barrel)
		assert.Equal(t, 1, count(u, config.ItemFrameworkCoupling), "chunk is still from lodash")
	}
}

func TestTypeDeclaredInADeclarationFileResolves(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/types.d.ts":        "export interface User {}\nexport declare namespace API { type Id = string; }\n",
		"src/legacy.d.mts":      "export declare class Legacy {}\n",
		"src/models/index.d.ts": "export type Plan = \"gold\";\n",
		"src/a.ts": "import type { User, API } from \"./types\";\nimport { Legacy } from \"./legacy.mjs\";\n" +
			"import type { Plan } from \"./models\";\n" +
			"export function f(u: User, l: Legacy, p: Plan) { return [u, l, p, API]; }\n",
	})
	assert.Equal(t, 3, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling))
	_, doubted := r.uncovered(config.ConstructUnresolvedImport)
	assert.False(t, doubted, "a namespace is a project value")
}

func TestTypeWinsOverAValueOfTheSameName(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/user.ts": "export namespace User { export const empty = {}; }\nexport interface User { id: string }\n",
		"src/a.ts":    "import { User } from \"./user\";\nexport function f(u: User) { return u; }\n",
	})
	assert.Equal(t, 1, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling))
}

func TestTypeDeclaredBeforeAValueOfTheSameNameStaysAType(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/user.ts": "export interface User { id: string }\nexport namespace User { export const empty = {}; }\n" +
			"export class Admin { user?: User }\n",
	})
	assert.Equal(t, 1, count(r.unit(t, "Admin"), config.ItemContextualCoupling))
}

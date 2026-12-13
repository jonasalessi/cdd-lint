package cmd

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tsModels is a project module with a type, an enum, a function and a constant.
var tsModels = map[string]string{
	"src/models/order.ts": "export class Order { id = \"\"; }\nexport enum Plan { Gold, Silver }\n" +
		"export function makeOrder(): Order { return new Order(); }\nexport const LIMIT = 3;\n",
	"src/models/index.ts": "export * from \"./order\";\n",
}

// withFiles merges extra over base into a new map.
func withFiles(base map[string]string, extra map[string]string) map[string]string {
	out := make(map[string]string, len(base)+len(extra))
	maps.Copy(out, base)
	maps.Copy(out, extra)
	return out
}

func TestAcceptanceCouplingCountsEachTypeOnce(t *testing.T) { // US-48, US-83
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, withFiles(tsModels, map[string]string{
		"src/a.ts": "import { Order } from \"./models/order\";\n\n" +
			"export function pick(a: Order, b: Order): Order { return a.id ? a : b; }\n",
	}))
	unit := run.unit(t, outsideTypes("src/a.ts"))
	assert.Equal(t, 1, unit.count("contextual_coupling"))
	refs := unit.occurrencesOf("contextual_coupling")
	require.Len(t, refs, 1, "explain reports the first reference only")
	assert.Equal(t, 3, refs[0].Line)
}

func TestAcceptanceFunctionsAndConstantsAreNotCoupling(t *testing.T) { // US-49, US-55
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, withFiles(tsModels, map[string]string{
		"src/a.ts": "import { makeOrder, LIMIT } from \"./models/order\";\n\n" +
			"export function f() { const o = makeOrder(); return LIMIT + o.id.length; }\n",
	}))
	assert.Equal(t, 0, run.unit(t, outsideTypes("src/a.ts")).count("contextual_coupling"))
}

func TestAcceptanceSamePackageTypesAreCoupling(t *testing.T) { // US-50
	java := measure(t, acceptanceConfig{lang: acceptanceJava}, map[string]string{
		javaDir + "Money.java": "package com.acme.app;\n\npublic class Money {}\n",
		javaDir + "Order.java": "package com.acme.app;\n\npublic class Order { Money total; Money tax; }\n",
	})
	assert.Equal(t, 1, java.unit(t, "Order").count("contextual_coupling"))

	kotlin := measure(t, acceptanceConfig{lang: acceptanceKotlin}, map[string]string{
		kotlinDir + "Money.kt": "package com.acme.app\n\nclass Money\n",
		kotlinDir + "Order.kt": "package com.acme.app\n\nclass Order(val total: Money, val tax: Money)\n",
	})
	assert.Equal(t, 1, kotlin.unit(t, "Order").count("contextual_coupling"))

	golang := measure(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
		"pkg/money.go": "package pkg\n\ntype Money struct{ cents int }\n",
		"pkg/order.go": "package pkg\n\ntype Order struct {\n\ttotal Money\n\ttax   Money\n}\n",
	})
	assert.Equal(t, 1, golang.unit(t, "Order").count("contextual_coupling"))
}

func TestAcceptanceJavaAndKotlinTypesAreCouplingToEachOther(t *testing.T) { // US-50
	files := map[string]string{
		javaDir + "Order.java":   "package com.acme.app;\n\npublic class Order { Money total; }\n",
		kotlinDir + "Money.kt":   "package com.acme.app\n\nclass Money(val cents: Long)\n",
		kotlinDir + "Invoice.kt": "package com.acme.app\n\nimport com.acme.app.Order\n\nclass Invoice(val order: Order)\n",
	}
	cfg := acceptanceConfig{lang: acceptanceJava, also: []acceptanceLanguage{acceptanceKotlin}}

	full := measure(t, cfg, files)
	assert.Equal(t, 1, full.unit(t, "Order").count("contextual_coupling"), "Java names a Kotlin type")
	assert.Equal(t, 1, full.unit(t, "Invoice").count("contextual_coupling"), "Kotlin imports a Java type")
	_, doubted := full.report.uncovered("unresolved_import")
	assert.False(t, doubted, "the import resolves")

	narrowed := checkJSON(t, acceptanceProject(t, cfg, files), javaDir+"Order.java").unit(t, "Order")
	assert.Equal(t, 1, narrowed.count("contextual_coupling"), "a narrowed run reads the Kotlin table too")
}

func TestAcceptanceBarrelsAndPathAliasesResolve(t *testing.T) { // US-51
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, withFiles(tsModels, map[string]string{
		"src/a.ts": "import { Order } from \"./models\";\nexport function f(o: Order) { return o; }\n",
		"src/b.ts": "import { Order } from \"@app/models/order\";\nexport function g(o: Order) { return o; }\n",
	}))
	assert.Equal(t, 1, run.unit(t, outsideTypes("src/a.ts")).count("contextual_coupling"))
	assert.Equal(t, 1, run.unit(t, outsideTypes("src/b.ts")).count("contextual_coupling"))
}

func TestAcceptanceJavaInlineQualifiedNameIsCoupling(t *testing.T) { // US-52
	run := measure(t, acceptanceConfig{lang: acceptanceJava}, map[string]string{
		"src/main/java/com/acme/money/Money.java": "package com.acme.money;\n\npublic class Money {}\n",
		javaDir + "Order.java":                    "package com.acme.app;\n\npublic class Order { com.acme.money.Money total; }\n",
	})
	assert.Equal(t, 1, run.unit(t, "Order").count("contextual_coupling"))
}

func TestAcceptanceEnumMemberAccessNamesTheType(t *testing.T) { // US-53
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, withFiles(tsModels, map[string]string{
		"src/a.ts": "import { Plan } from \"./models/order\";\nexport const gold = () => Plan.Gold;\n",
	}))
	assert.Equal(t, 1, run.unit(t, outsideTypes("src/a.ts")).count("contextual_coupling"))
}

func TestAcceptanceShadowedNamesAreNotTypes(t *testing.T) { // US-54
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, withFiles(tsModels, map[string]string{
		"src/a.ts": "import { Order } from \"./models/order\";\nvoid Order;\n" +
			"export function f() { const Order = 1; return Order + 1; }\n",
	}))
	unit := run.unit(t, outsideTypes("src/a.ts"))
	refs := unit.occurrencesOf("contextual_coupling")
	require.Len(t, refs, 1, "only the module-level use names the class")
	assert.Equal(t, 2, refs[0].Line)
}

func TestAcceptanceSameFileTypesDependOnTheUnitMode(t *testing.T) { // US-56
	files := map[string]string{"src/a.ts": "export class Money {}\nexport class Order { total?: Money; }\n"}
	assert.Equal(
		t,
		1,
		measure(t, acceptanceConfig{lang: acceptanceTS}, files).unit(t, "Order").count("contextual_coupling"),
	)
	assert.Equal(
		t,
		0,
		measure(
			t,
			acceptanceConfig{lang: acceptanceTS, unit: "file"},
			files,
		).unit(t, "src/a.ts").
			count("contextual_coupling"),
	)
}

func TestAcceptanceFrameworkTypesCostNothingUnlessConfigured(t *testing.T) { // US-57, US-58
	files := map[string]string{
		"src/a.ts": "import { Disposable } from \"vscode\";\nexport function f(d: Disposable, e: Disposable) { return [d, e]; }\n",
	}
	off := measure(t, acceptanceConfig{lang: acceptanceTS}, files).unit(t, outsideTypes("src/a.ts"))
	assert.Equal(t, 0, off.count("contextual_coupling"))
	assert.Equal(t, 0, off.count("framework_coupling"))

	items := allItemsAt(acceptanceTS, "1")
	items["framework_coupling"] = "1"
	on := measure(t, acceptanceConfig{lang: acceptanceTS, items: items}, files).unit(t, outsideTypes("src/a.ts"))
	assert.Equal(t, 1, on.count("framework_coupling"))
}

func TestAcceptanceUnresolvedInternalImportIsADoubt(t *testing.T) { // US-60
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, map[string]string{
		"src/a.ts": "import { Ghost } from \"./missing\";\nexport function f(g: Ghost) { return g; }\n",
	})
	assert.Equal(t, 0, run.unit(t, outsideTypes("src/a.ts")).count("contextual_coupling"))
	doubt, ok := run.report.uncovered("unresolved_import")
	require.True(t, ok)
	assert.Equal(t, "doubt", doubt.Reason)
}

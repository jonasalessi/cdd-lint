package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The Kotlin rules that need the project table, at the CLI seam. The rules
// a single file shows are pinned in internal/analyze/kotlin.

// kotlinProject measures the Kotlin sources of package com.acme.app, each
// given as file name and body.
func kotlinProject(t *testing.T, sources map[string]string) acceptanceRun {
	t.Helper()
	files := map[string]string{}
	for name, body := range sources {
		files[kotlinDir+name] = "package com.acme.app\n\n" + body
	}
	return measure(t, acceptanceConfig{lang: acceptanceKotlin}, files)
}

func TestCheckKotlinConstructorCallNamesTheType(t *testing.T) {
	run := kotlinProject(t, map[string]string{
		"Money.kt": "class Money(val cents: Int)\n",
		"Order.kt": "class Order {\n    fun zero() = Money(0)\n}\n",
	})
	assert.Equal(t, 1, run.unit(t, "Order").count("contextual_coupling"))
}

func TestCheckKotlinProjectFunctionIsNotCoupling(t *testing.T) {
	run := kotlinProject(t, map[string]string{
		"Util.kt":  "fun format(n: Int) = n.toString()\n\nval LIMIT = 3\n",
		"Order.kt": "class Order {\n    fun label() = format(LIMIT)\n}\n",
	})
	assert.Equal(t, 0, run.unit(t, "Order").count("contextual_coupling"))
}

func TestCheckKotlinImportAliasResolvesTheProjectType(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin}, map[string]string{
		"src/main/kotlin/com/acme/money/Money.kt": "package com.acme.money\n\nclass Money\n",
		kotlinDir + "Order.kt": "package com.acme.app\n\nimport com.acme.money.Money as Cash\n\n" +
			"class Order(val total: Cash, val tax: com.acme.money.Money)\n",
	})
	assert.Equal(t, 1, run.unit(t, "Order").count("contextual_coupling"))
}

func TestCheckKotlinNamedObjectsInheritButAnonymousOnesDoNot(t *testing.T) {
	run := kotlinProject(t, map[string]string{
		"Base.kt": "open class Base\n",
		"Single.kt": "object Single : Base()\n\nclass Holder {\n    companion object : Base()\n\n" +
			"    val listener = object : Base() {}\n}\n",
	})
	assert.Equal(t, 1, run.unit(t, "Single").count("inheritance"))
	assert.Equal(t, 1, run.unit(t, "Holder").count("inheritance"), "the companion, not the object expression")
}

func TestCheckKotlinEnumEntryNamesItsType(t *testing.T) {
	run := kotlinProject(t, map[string]string{
		"Plan.kt":  "enum class Plan { GOLD }\n",
		"Order.kt": "class Order {\n    fun plan() = Plan.GOLD\n}\n",
	})
	assert.Equal(t, 1, run.unit(t, "Order").count("contextual_coupling"))
}

func TestCheckKotlinTypeAliasIsAUnit(t *testing.T) {
	run := kotlinProject(t, map[string]string{
		"Money.kt": "class Money\n\ntypealias Wallet = List<Money>\n",
	})
	wallet := run.unit(t, "Wallet")
	assert.Equal(t, "typealias", wallet.Kind)
	assert.Equal(t, 1, wallet.count("contextual_coupling"))
}

func TestCheckKotlinSyntaxErrorIsAWarning(t *testing.T) {
	run := kotlinProject(t, map[string]string{
		"Greeter.kt": "class Greeter\n",
		"Broken.kt":  "class Oops {\n    fun f( {\n}\n",
	})
	assert.Contains(t, run.stdout, "syntax error")
	assert.True(t, run.hasUnit("Greeter"))
}

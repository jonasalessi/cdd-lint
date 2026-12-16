package jvm_test

import (
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// moneyFile declares the project class Money and its nested type Currency.
var moneyFile = map[string]string{
	"src/com/acme/shared/Money.java": "package com.acme.shared;\n\npublic class Money {\n" +
		"    public static class Currency {}\n}\n",
}

// withFile returns files plus one more file at path.
func withFile(files map[string]string, path, src string) map[string]string {
	out := maps.Clone(files)
	out[path] = src
	return out
}

// invoiceJava and invoiceKotlin are where each case writes its unit Invoice.
const (
	invoiceJava   = "src/com/acme/billing/Invoice.java"
	invoiceKotlin = "src/com/acme/billing/Invoice.kt"
)

func TestANameResolvesTheWayTheCompilerResolvesIt(t *testing.T) {
	cases := []struct {
		name, path, src string
		item            config.ItemID
		want            []string
	}{
		{"a type of the same package", "src/com/acme/shared/Invoice.java",
			"package com.acme.shared;\n\nclass Invoice { Money total; }\n",
			config.ItemContextualCoupling, []string{"com.acme.shared.Money"}},
		{"a single-type import", invoiceJava,
			"package com.acme.billing;\n\nimport com.acme.shared.Money;\n\nclass Invoice { Money total; }\n",
			config.ItemContextualCoupling, []string{"com.acme.shared.Money"}},
		{"an on-demand import of a package", invoiceJava,
			"package com.acme.billing;\n\nimport com.acme.shared.*;\n\nclass Invoice { Money total; }\n",
			config.ItemContextualCoupling, []string{"com.acme.shared.Money"}},
		{"an on-demand import of a type's nested types", invoiceJava,
			"package com.acme.billing;\n\nimport com.acme.shared.Money.*;\n\nclass Invoice { Currency currency; }\n",
			config.ItemContextualCoupling, []string{"com.acme.shared.Money"}},
		{"a nested type through its top-level type", invoiceJava,
			"package com.acme.billing;\n\nimport com.acme.shared.Money;\n\nclass Invoice { Money.Currency c; }\n",
			config.ItemContextualCoupling, []string{"com.acme.shared.Money"}},
		{"a project type written with its package", invoiceJava,
			"package com.acme.billing;\n\nclass Invoice { com.acme.shared.Money total; }\n",
			config.ItemContextualCoupling, []string{"com.acme.shared.Money"}},
		{"a Java type named from Kotlin", invoiceKotlin,
			"package com.acme.billing\n\nimport com.acme.shared.Money\n\nclass Invoice(val total: Money)\n",
			config.ItemContextualCoupling, []string{"com.acme.shared.Money"}},
		{"a JDK type written with its package", invoiceJava,
			"package com.acme.billing;\n\nclass Invoice { java.time.Instant issuedAt; }\n",
			config.ItemStdlibCoupling, []string{"java.time.Instant"}},
		{"an imported external function called from Kotlin", invoiceKotlin,
			"package com.acme.billing\n\nimport org.lib.make\n\nclass Invoice { fun f() = make() }\n",
			config.ItemFrameworkCoupling, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := measureProject(t, withFile(moneyFile, tc.path, tc.src))
			assert.Equal(t, tc.want, keysOf(unitNamed(t, res, "Invoice"), tc.item))
		})
	}
}

func TestAUnitNamingItselfWithItsPackageIsNoCoupling(t *testing.T) {
	src := "package com.acme.billing;\n\nclass Invoice { com.acme.billing.Invoice next; }\n"
	res := measureProject(t, map[string]string{invoiceJava: src})
	assert.Empty(t, keysOf(unitNamed(t, res, "Invoice"), config.ItemContextualCoupling))
}

func TestAnInternalImportTheProjectLacksIsADoubtNotCoupling(t *testing.T) {
	src := "package com.acme.billing;\n\nimport com.acme.dto.OrderDto;\n\nclass Invoice { OrderDto order; }\n"
	res := measureProject(t, map[string]string{invoiceJava: src})
	assert.Empty(t, keysOf(unitNamed(t, res, "Invoice"), config.ItemContextualCoupling))
	assert.Equal(t, 1, uncovered(res, javaLanguage, config.ConstructUnresolvedImport))
}

// formatFile declares the project function format outside any type.
var formatFile = map[string]string{
	"src/com/acme/billing/Format.kt": "package com.acme.billing\n\nfun format(cents: Int) = cents / 100\n",
}

func TestACallOfAProjectFunctionIsNoCoupling(t *testing.T) {
	files := withFile(formatFile, invoiceKotlin, "package com.acme.billing\n\nclass Invoice { fun f() = format(1) }\n")
	files["src/com/acme/shop/Receipt.kt"] = "package com.acme.shop\n\nimport com.acme.billing.format\n\n" +
		"class Receipt { fun f() = format(2) }\n"
	res := measureProject(t, files)
	assert.Empty(t, keysOf(unitNamed(t, res, "Invoice"), config.ItemContextualCoupling))
	assert.Empty(t, keysOf(unitNamed(t, res, "Receipt"), config.ItemContextualCoupling))
	unconfigured := measureProject(t, files, withoutItem(config.ItemContextualCoupling))
	assert.Equal(t, 2, uncovered(unconfigured, kotlinLanguage, config.ConstructProjectFunction))
}

func TestAnImportOfAProjectTypesMembersNamesAProjectFunction(t *testing.T) {
	rates := "package com.acme.shared;\n\npublic class Rates {\n    public static int rate() { return 1; }\n}\n"
	invoice := "package com.acme.billing;\n\nimport static com.acme.shared.Rates.rate;\n" +
		"import static com.acme.shared.Rates.*;\n\nclass Invoice { int f() { return rate(); } }\n"
	files := map[string]string{"src/com/acme/shared/Rates.java": rates, invoiceJava: invoice}
	res := measureProject(t, files)
	assert.Empty(t, keysOf(unitNamed(t, res, "Invoice"), config.ItemContextualCoupling))
	unconfigured := measureProject(t, files, withoutItem(config.ItemContextualCoupling))
	assert.Equal(t, 2, uncovered(unconfigured, javaLanguage, config.ConstructProjectFunction))
}

func TestAnImportOfARootPackageNameResolves(t *testing.T) {
	files := map[string]string{
		"src/Tool.kt": "class Tool\n\nfun helper() = 1\n",
		invoiceKotlin: "package com.acme.billing\n\nimport Tool\nimport helper\n\n" +
			"class Invoice(val tool: Tool) { fun f() = helper() }\n",
	}
	res := measureProject(t, files)
	assert.Equal(t, []string{"Tool"}, keysOf(unitNamed(t, res, "Invoice"), config.ItemContextualCoupling))
	assert.Zero(t, uncovered(res, kotlinLanguage, config.ConstructUnresolvedImport))
}

// longImportPath is a project path of a hundred thousand segments.
var longImportPath = "com.acme." + strings.Repeat("deep.", 100_000) + "Money"

func TestAnImportOfAHundredThousandSegmentsIsADoubtFoundInTime(t *testing.T) {
	javaSrc := "package com.acme.billing;\n\nimport " + longImportPath + ";\n\nclass Invoice {}\n"
	files := withFile(moneyFile, invoiceJava, javaSrc)
	files[invoiceKotlin] = "package com.acme.billing\n\nimport " + longImportPath + "\n\nclass Bill\n"
	res := measureWithin(t, 10*time.Second, files)
	assert.Equal(t, 1, uncovered(res, javaLanguage, config.ConstructUnresolvedImport))
	assert.Equal(t, 1, uncovered(res, kotlinLanguage, config.ConstructUnresolvedImport))
}

// measureWithin runs measureProject over files, failing when it takes
// longer than bound.
func measureWithin(t *testing.T, bound time.Duration, files map[string]string) analyze.RunResult {
	t.Helper()
	done := make(chan analyze.RunResult, 1)
	go func() { done <- measureProject(t, files) }()
	select {
	case res := <-done:
		return res
	case <-time.After(bound):
		t.Fatalf("measuring took longer than %s", bound)
		return analyze.RunResult{}
	}
}

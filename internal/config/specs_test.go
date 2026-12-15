package config

import "context"

// The config tests never import the real registry: they run against the
// synthetic languages below, so adding a real language changes no golden
// here. The wording and defaults mirror what the golden files encode.
const (
	// langAlpha supports every core item, JVM style.
	langAlpha Language = "alpha"
	// langBeta supports the Kotlin-style items.
	langBeta Language = "beta"
	// langGamma supports the Go-style items: no exception handling, no
	// inheritance.
	langGamma Language = "gamma"
	// langDelta supports the TypeScript-style items.
	langDelta Language = "delta"
)

func noPackages(context.Context, string) ([]string, error) { return nil, nil }

// describe gives every item the same wording, prefixed by the language.
func describe(prefix string, items []ItemID) map[ItemID]string {
	out := make(map[ItemID]string, len(items))
	for _, id := range items {
		out[id] = prefix + " " + string(id)
	}
	return out
}

var alphaItems = []ItemID{
	ItemConditionalBranch, ItemSwitchCase, ItemConditionalExpression, ItemLoop, ItemNestedLoop,
	ItemLogicalOperator, ItemExceptionHandling, ItemContextualCoupling, ItemFunctionArgument, ItemInheritance,
	ItemFrameworkCoupling, ItemStdlibCoupling, ItemLocalVariable,
}

func alphaSpec() LanguageSpec {
	return LanguageSpec{
		ID:             langAlpha,
		DisplayName:    "Alpha",
		Extensions:     []string{".alpha"},
		Items:          alphaItems,
		Descriptions:   describe("alpha", alphaItems),
		PackageExample: "com.acme.app",
		LimitExamples:  []string{`# ".*/adapters/.*": 8`, `# ".*Dto\\.java": 20`},
		DetectPackages: noPackages,
	}
}

var betaItems = []ItemID{
	ItemConditionalBranch, ItemSwitchCase, ItemLoop, ItemNestedLoop, ItemLogicalOperator,
	ItemOptionalChaining, ItemExceptionHandling, ItemContextualCoupling, ItemFunctionArgument, ItemInheritance,
}

func betaSpec() LanguageSpec {
	return LanguageSpec{
		ID:             langBeta,
		DisplayName:    "Beta",
		Extensions:     []string{".beta"},
		Items:          betaItems,
		Descriptions:   describe("beta", betaItems),
		PackageExample: "com.acme.app",
		LimitExamples:  []string{`# ".*/adapters/.*": 8`},
		DetectPackages: noPackages,
	}
}

var gammaItems = []ItemID{
	ItemConditionalBranch, ItemErrorCheck, ItemSwitchCase, ItemLoop, ItemNestedLoop,
	ItemLogicalOperator, ItemContextualCoupling, ItemFunctionArgument,
}

func gammaSpec() LanguageSpec {
	return LanguageSpec{
		ID:           langGamma,
		DisplayName:  "Gamma",
		Extensions:   []string{".gamma"},
		Items:        gammaItems,
		Descriptions: describe("gamma", gammaItems),
		Covers: map[ItemID][]ConstructID{
			ItemConditionalBranch: {ConstructIf, ConstructElse},
			ItemErrorCheck:        {ConstructErrorCheck},
		},
		PackageExample: "github.com/acme/api",
		LimitExamples:  []string{`# ".*/adapters/.*": 8`},
		DetectPackages: noPackages,
	}
}

var deltaItems = []ItemID{
	ItemConditionalBranch, ItemSwitchCase, ItemConditionalExpression, ItemLoop, ItemLogicalOperator,
	ItemOptionalChaining, ItemExceptionHandling, ItemContextualCoupling, ItemFunctionArgument, ItemInheritance,
}

func deltaSpec() LanguageSpec {
	return LanguageSpec{
		ID:             langDelta,
		DisplayName:    "Delta",
		Extensions:     []string{".delta"},
		Items:          deltaItems,
		Descriptions:   describe("delta", deltaItems),
		PackageExample: "@app/",
		LimitExamples:  []string{`# ".*/adapters/.*": 8`},
		DetectPackages: noPackages,
	}
}

// testSpecs is the roster every config test runs against, in render order.
func testSpecs() []LanguageSpec {
	return []LanguageSpec{alphaSpec(), betaSpec(), gammaSpec(), deltaSpec()}
}

// Package kotlin is the home of the Kotlin language: its spec, the analyzer
// that reads Kotlin files into units, and the package-declaration based
// prefix detection it shares with Java.
package kotlin

import (
	"context"
	"maps"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// extKotlin is the one extension the analyzer reads. Kotlin scripts (.kts)
// are build files and one-off tooling, not the code a limit is set for, so
// neither the analyzer nor the package detection opens them.
const extKotlin = ".kt"

// extensions is the roster the spec and the package detection share.
var extensions = [...]string{extKotlin}

// items are the items the analyzer counts, in the order cdd init writes
// them.
var items = [...]config.ItemID{
	config.ItemConditionalBranch,
	config.ItemSwitchCase,
	config.ItemLoop,
	config.ItemNestedLoop,
	config.ItemExceptionHandling,
	config.ItemLogicalOperator,
	config.ItemOptionalChaining,
	config.ItemContextualCoupling,
	config.ItemFunctionArgument,
	config.ItemInheritance,
	config.ItemFrameworkCoupling,
	config.ItemStdlibCoupling,
	config.ItemLocalVariable,
}

// defaultItems are the Java defaults, 1 point each, plus optional chaining
// at 0 points: `?.` and `?:` show in the breakdown and add nothing.
func defaultItems() map[config.ItemID]config.ItemSetting {
	out := jvm.OnePointEach(items[:10])
	out[config.ItemOptionalChaining] = config.ItemSetting{Points: 0, AppliesTo: config.SideBoth}
	return out
}

// covers lists, per item, the constructs it counts or explicitly excludes.
var covers = map[config.ItemID][]config.ConstructID{
	config.ItemConditionalBranch: {config.ConstructIf, config.ConstructElseIf, config.ConstructElse,
		config.ConstructCase, config.ConstructDefault},
	config.ItemSwitchCase: {config.ConstructCase, config.ConstructDefault},
	config.ItemExceptionHandling: {config.ConstructTry, config.ConstructCatch, config.ConstructFinally,
		config.ConstructThrow},
	config.ItemContextualCoupling: {config.ConstructProjectType, config.ConstructProjectFunction},
	config.ItemFunctionArgument:   {config.ConstructFunctionArgument},
	config.ItemLoop: {config.ConstructLoop, config.ConstructNestedLoop,
		config.ConstructHigherOrderIteration},
	config.ItemNestedLoop: {config.ConstructNestedLoop},
	config.ItemLogicalOperator: {config.ConstructLogicalOperator, config.ConstructOptionalChain,
		config.ConstructElvis},
	config.ItemOptionalChaining: {config.ConstructOptionalChain, config.ConstructElvis},
	config.ItemInheritance: {config.ConstructExtendsClass, config.ConstructImplements,
		config.ConstructInterfaceExtends, config.ConstructAnonymousClass},
}

// descriptions is the one-line rule of each item.
var descriptions = map[config.ItemID]string{
	config.ItemConditionalBranch:  "each if (as an expression too), else if and final else (not when)",
	config.ItemSwitchCase:         "each when arm, the else arm included",
	config.ItemExceptionHandling:  "try (as an expression too), each catch, finally; not throw",
	config.ItemContextualCoupling: "each distinct project type the unit names (not functions, constants or library types)",
	config.ItemFunctionArgument:   "each lambda (trailing too), anonymous function or callable reference passed in a call",
	config.ItemLoop:               "each for, while and do-while, nested loops included (not map, filter or forEach)",
	config.ItemNestedLoop:         "one more per loop inside another loop of the same function (not across a lambda)",
	config.ItemLogicalOperator:    "each && and || (not !, not infix and/or, not ?. or ?:)",
	config.ItemOptionalChaining:   "each ?. and each Elvis ?:",
	config.ItemInheritance: "each supertype that is a project class, with or without a constructor call " +
		"(not interfaces)",
	config.ItemFrameworkCoupling: "each distinct framework or third-party type named",
	config.ItemStdlibCoupling:    "each distinct kotlin.* or JDK type named",
	config.ItemLocalVariable:     "each property, val/var constructor parameter and for binding",
}

// Spec returns the Kotlin language spec. Every call returns fresh slices
// and maps, so a caller that edits them edits its own copy.
func Spec() config.LanguageSpec {
	return config.LanguageSpec{
		ID:             "kotlin",
		DisplayName:    "Kotlin",
		Extensions:     slices.Clone(extensions[:]),
		Items:          slices.Clone(items[:]),
		Covers:         jvm.CloneCovers(covers),
		Descriptions:   maps.Clone(descriptions),
		Defaults:       defaults(),
		PackageExample: "com.acme.app",
		LimitExamples:  []string{`# ".*/adapters/.*": 8`},
		DetectPackages: detectPackages,
		SharedTable:    jvm.SharedTable,
	}
}

// defaults is what cdd init writes for Kotlin: the items, limits and test
// globs of Java.
func defaults() config.Defaults {
	return config.Defaults{
		Unit:      config.UnitType,
		Limit:     7,
		TestLimit: 10,
		Tests:     []string{"**/src/test/**"},
		Exclude:   []string{"**/build/**", "**/target/**"},
		Items:     defaultItems(),
	}
}

// detectPackages reduces the package declarations of the Kotlin sources
// under root to their shortest telling prefixes.
func detectPackages(ctx context.Context, root string) ([]string, error) {
	return jvm.Prefixes(ctx, root, extensions[:])
}

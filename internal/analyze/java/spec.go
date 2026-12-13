// Package java is the home of the Java language: its spec, the analyzer
// that reads Java files into units, and the package-declaration based
// prefix detection it shares with Kotlin.
package java

import (
	"context"
	"maps"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// extJava is the one extension the analyzer reads.
const extJava = ".java"

// extensions is the roster the spec and the package detection share.
var extensions = [...]string{extJava}

// items are the items the analyzer counts, in the order cdd init writes
// them.
var items = [...]config.ItemID{
	config.ItemConditionalBranch,
	config.ItemSwitchCase,
	config.ItemConditionalExpression,
	config.ItemLoop,
	config.ItemNestedLoop,
	config.ItemExceptionHandling,
	config.ItemLogicalOperator,
	config.ItemContextualCoupling,
	config.ItemFunctionArgument,
	config.ItemInheritance,
	config.ItemFrameworkCoupling,
	config.ItemStdlibCoupling,
	config.ItemLocalVariable,
}

// defaultItems are the items of the Java template, 1 point each.
var defaultItems = items[:10]

// covers lists, per item, the constructs it counts or explicitly excludes.
var covers = map[config.ItemID][]config.ConstructID{
	config.ItemConditionalBranch: {config.ConstructIf, config.ConstructElseIf, config.ConstructElse,
		config.ConstructTernary, config.ConstructCase, config.ConstructDefault},
	config.ItemSwitchCase:            {config.ConstructCase, config.ConstructDefault},
	config.ItemConditionalExpression: {config.ConstructTernary},
	config.ItemLoop:                  {config.ConstructLoop, config.ConstructHigherOrderIteration},
	config.ItemNestedLoop:            {config.ConstructNestedLoop},
	config.ItemExceptionHandling: {config.ConstructTry, config.ConstructCatch, config.ConstructFinally,
		config.ConstructThrow},
	config.ItemLogicalOperator:    {config.ConstructLogicalOperator},
	config.ItemContextualCoupling: {config.ConstructProjectType, config.ConstructProjectFunction},
	config.ItemFunctionArgument:   {config.ConstructFunctionArgument, config.ConstructAnonymousClass},
	config.ItemInheritance: {config.ConstructExtendsClass, config.ConstructImplements,
		config.ConstructInterfaceExtends, config.ConstructAnonymousClass},
}

// descriptions is the one-line rule of each item.
var descriptions = map[config.ItemID]string{
	config.ItemConditionalBranch:     "each if, else if and final else (not the ternary, not switch)",
	config.ItemSwitchCase:            "each case keyword and each default; `case A, B ->` is 1, `case A: case B:` is 2",
	config.ItemConditionalExpression: "each ternary operator",
	config.ItemLoop:                  "each for, for-each, while and do-while (not Stream or collection calls)",
	config.ItemNestedLoop:            "one more per loop inside another loop of the same method (not across a lambda)",
	config.ItemExceptionHandling:     "try (with resources too), each catch (multi-catch is 1), finally; not throw/throws",
	config.ItemLogicalOperator:       "each && and || (not !, not bitwise)",
	config.ItemContextualCoupling:    "each distinct project type the unit names (not JDK, framework or library types)",
	config.ItemFunctionArgument:      "each lambda, method reference or anonymous class passed in a call",
	config.ItemInheritance:           "each extends of a project class (not implements, not interface extends)",
	config.ItemFrameworkCoupling:     "each distinct framework or third-party type named",
	config.ItemStdlibCoupling:        "each distinct JDK type named (java.*, javax.*, jdk.*)",
	config.ItemLocalVariable:         "each local, field, constant, resource, for-each binding and record component",
}

// Spec returns the Java language spec. Every call returns fresh slices and
// maps, so a caller that edits them edits its own copy.
func Spec() config.LanguageSpec {
	return config.LanguageSpec{
		ID:             "java",
		DisplayName:    "Java",
		Extensions:     slices.Clone(extensions[:]),
		Items:          slices.Clone(items[:]),
		Covers:         jvm.CloneCovers(covers),
		Descriptions:   maps.Clone(descriptions),
		Defaults:       defaults(),
		PackageExample: "com.acme.app",
		LimitExamples:  []string{`# ".*/adapters/.*": 8`, `# ".*Dto\\.java": 20`},
		DetectPackages: detectPackages,
		SharedTable:    jvm.SharedTable,
	}
}

// defaults is what cdd init writes for Java: the Java template.
func defaults() config.Defaults {
	return config.Defaults{
		Unit:      config.UnitType,
		Limit:     7,
		TestLimit: 10,
		Tests:     []string{"**/src/test/**"},
		Exclude: []string{"**/src/main/java/**/config/**", "**/src/main/java/**/dto/**",
			"**/generated/**", "**/build/**", "**/target/**"},
		Items: jvm.OnePointEach(defaultItems),
	}
}

// detectPackages reduces the package declarations of the Java sources under
// root to their shortest telling prefixes.
func detectPackages(ctx context.Context, root string) ([]string, error) {
	return jvm.Prefixes(ctx, root, extensions[:])
}

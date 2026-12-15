// Package typescript analyzes TypeScript source code for Intrinsic Complexity
// Points and supplies its language configuration and package detection.
package typescript

import (
	"context"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// Words of the grammar and of the source that are spelled like a vocabulary
// id. They live here because spec.go is where ids may be spelled out.
const (
	nodeDecorator = "decorator"
	tokenDefault  = "default"
	// exportDefault is the name a default export is imported under.
	exportDefault = "default"
)

// The Kind values of a TypeScript type unit.
const (
	unitClass     = "class"
	unitInterface = "interface"
	unitEnum      = "enum"
	unitAlias     = "type"
)

// Spec returns the TypeScript language spec: the items of the
// TypeScript template plus the optional cdd-lint items. Every call returns
// fresh slices and maps.
func Spec() config.LanguageSpec {
	return config.LanguageSpec{
		ID:             "typescript",
		DisplayName:    "TypeScript",
		Extensions:     slices.Clone(typeScriptExtensions[:]),
		Items:          items(),
		Covers:         covers(),
		Descriptions:   descriptions(),
		Defaults:       defaults(),
		PackageExample: "@app/",
		LimitExamples:  []string{`# ".*/adapters/.*": 8`},
		DetectPackages: detectPackages,
	}
}

// items are the items the TypeScript analyzer counts, in the order cdd init
// writes them.
func items() []config.ItemID {
	return []config.ItemID{
		config.ItemConditionalBranch,
		config.ItemSwitchCase,
		config.ItemConditionalExpression,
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
}

// covers lists the constructs each item counts or explicitly excludes, from
// the "Counts" and "Does not count" columns of the item table. The loop rule
// names nested loops, and function_argument names the then/catch callbacks,
// so they cover those constructs.
func covers() map[config.ItemID][]config.ConstructID {
	return map[config.ItemID][]config.ConstructID{
		config.ItemConditionalBranch: {
			config.ConstructIf, config.ConstructElseIf, config.ConstructElse,
			config.ConstructTernary, config.ConstructCase, config.ConstructDefault,
		},
		config.ItemSwitchCase:            {config.ConstructCase, config.ConstructDefault},
		config.ItemConditionalExpression: {config.ConstructTernary},
		config.ItemLoop: {
			config.ConstructLoop, config.ConstructNestedLoop, config.ConstructHigherOrderIteration,
		},
		config.ItemNestedLoop: {config.ConstructNestedLoop},
		config.ItemExceptionHandling: {
			config.ConstructTry, config.ConstructCatch, config.ConstructFinally,
			config.ConstructThrow, config.ConstructPromiseCatch,
		},
		config.ItemLogicalOperator: {
			config.ConstructLogicalOperator, config.ConstructLogicalAssignment,
			config.ConstructNullish, config.ConstructOptionalChain,
		},
		config.ItemOptionalChaining:   {config.ConstructOptionalChain, config.ConstructNullish},
		config.ItemContextualCoupling: {config.ConstructProjectType, config.ConstructProjectFunction},
		config.ItemFunctionArgument: {
			config.ConstructFunctionArgument, config.ConstructFunctionProp, config.ConstructHigherOrderIteration,
			config.ConstructPromiseCatch,
		},
		config.ItemInheritance: {
			config.ConstructExtendsClass, config.ConstructImplements,
			config.ConstructInterfaceExtends, config.ConstructAnonymousClass,
		},
	}
}

// descriptions is the one-line rule of each item, from the
// TypeScript template.
func descriptions() map[config.ItemID]string {
	return map[config.ItemID]string{
		config.ItemConditionalBranch:     "each if, else if and final else; not the ternary, not switch",
		config.ItemSwitchCase:            "each case keyword and each default of a switch; stacked labels count 1 each",
		config.ItemConditionalExpression: "each ternary operator, JSX included",
		config.ItemLoop: "each for, for...of, for...in, for await, while and do...while, nested loops included; " +
			"not map, filter, forEach and other iteration methods",
		config.ItemNestedLoop:        "one more for each loop inside another loop of the same function",
		config.ItemExceptionHandling: "the try, each catch and the finally; not throw, not a Promise .catch()",
		config.ItemLogicalOperator:   "each && and ||; not !, ?? or ?.; &&= and ||= are doubts",
		config.ItemOptionalChaining:  "each ?., ?? and ??=",
		config.ItemContextualCoupling: "each distinct project class, interface, type alias or enum the unit names " +
			"outside import lines, through relative paths, tsconfig paths or internal prefixes; " +
			"not project functions, constants or function components",
		config.ItemFunctionArgument: "each arrow function, function expression or function name passed as a call " +
			"argument, then/catch and hook callbacks included; not a JSX prop",
		config.ItemInheritance:       "each extends of a project class; not implements, interface extends or a package class",
		config.ItemFrameworkCoupling: "each distinct name the unit uses from a third-party package",
		config.ItemStdlibCoupling:    "each distinct name the unit uses from a Node.js built-in module (node:fs, path)",
		config.ItemLocalVariable:     "each variable declarator, class field and for...of / for...in binding",
	}
}

// defaults is the TypeScript template: one unit per file, limit 7,
// test limit 10, and the template's test and ignore globs.
func defaults() config.Defaults {
	return config.Defaults{
		Unit:      config.UnitFile,
		Limit:     7,
		TestLimit: 10,
		Tests: []string{
			"**/*.test.ts", "**/*.test.tsx", "**/*.spec.ts", "**/*.spec.tsx",
			"**/*.test.mts", "**/*.spec.mts", "**/*.test.cts", "**/*.spec.cts",
			"**/__tests__/**",
		},
		Exclude: []string{
			"**/node_modules/**", "**/dist/**", "**/*.d.ts", "**/*.d.mts", "**/*.d.cts",
			"**/generated/**",
		},
		Items: defaultItems(),
	}
}

// defaultItems are the template's items: one point each, optional chaining
// at 0 and function arguments on the production side only.
func defaultItems() map[config.ItemID]config.ItemSetting {
	out := map[config.ItemID]config.ItemSetting{}
	for _, id := range []config.ItemID{
		config.ItemConditionalBranch, config.ItemSwitchCase, config.ItemConditionalExpression,
		config.ItemLoop, config.ItemExceptionHandling, config.ItemLogicalOperator,
		config.ItemContextualCoupling, config.ItemInheritance,
	} {
		out[id] = config.ItemSetting{Points: 1, AppliesTo: config.SideBoth}
	}
	out[config.ItemOptionalChaining] = config.ItemSetting{Points: 0, AppliesTo: config.SideBoth}
	out[config.ItemFunctionArgument] = config.ItemSetting{Points: 1, AppliesTo: config.SideProduction}
	return out
}

// detectPackages returns the compilerOptions.paths keys of
// <root>/tsconfig.json with the trailing "*" stripped, so "@app/*" becomes
// "@app/". A missing or unreadable tsconfig yields no prefixes.
func detectPackages(ctx context.Context, root string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cfg, err := readTSConfig(root)
	if err != nil {
		return nil, err
	}
	return cfg.aliasPrefixes(), nil
}

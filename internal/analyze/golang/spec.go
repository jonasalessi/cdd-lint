// Package golang is the home of the Go language: the data cdd init and the
// configuration need, the go.mod based package detection, and the analyzer.
// The directory is named golang because go is a keyword.
package golang

import (
	"context"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// extGo is the one extension the analyzer reads.
const extGo = ".go"

// Spec returns the Go language spec: the items of the Go template,
// plus the optional cdd-lint items. Every call returns fresh slices and maps,
// so a caller that edits them edits its own copy.
func Spec() config.LanguageSpec {
	return config.LanguageSpec{
		ID:             "go",
		DisplayName:    "Go",
		Extensions:     []string{extGo},
		Items:          items(),
		Covers:         covers(),
		Descriptions:   descriptions(),
		Defaults:       defaults(),
		PackageExample: "github.com/acme/api",
		LimitExamples:  []string{`# ".*/adapters/.*": 8`},
		DetectPackages: detectPackages,
	}
}

// items are the items the Go analyzer counts, in the order cdd init writes
// them.
func items() []config.ItemID {
	return []config.ItemID{
		config.ItemConditionalBranch,
		config.ItemErrorCheck,
		config.ItemSwitchCase,
		config.ItemLoop,
		config.ItemNestedLoop,
		config.ItemLogicalOperator,
		config.ItemContextualCoupling,
		config.ItemFunctionArgument,
		config.ItemFrameworkCoupling,
		config.ItemStdlibCoupling,
		config.ItemLocalVariable,
	}
}

// covers lists the constructs each item counts or explicitly excludes.
// The loop rule names nested loops, and function_argument names the target
// of `defer`, so they cover those constructs. No item names recover.
func covers() map[config.ItemID][]config.ConstructID {
	return map[config.ItemID][]config.ConstructID{
		config.ItemConditionalBranch: {
			config.ConstructIf, config.ConstructElseIf, config.ConstructElse, config.ConstructErrorCheck,
		},
		config.ItemErrorCheck:      {config.ConstructErrorCheck},
		config.ItemSwitchCase:      {config.ConstructCase, config.ConstructDefault},
		config.ItemLoop:            {config.ConstructLoop, config.ConstructNestedLoop},
		config.ItemNestedLoop:      {config.ConstructNestedLoop},
		config.ItemLogicalOperator: {config.ConstructLogicalOperator},
		config.ItemContextualCoupling: {
			config.ConstructProjectType, config.ConstructProjectFunction, config.ConstructEmbedding,
		},
		config.ItemFunctionArgument: {config.ConstructFunctionArgument, config.ConstructDefer},
	}
}

// descriptions is the one-line rule of each item, from the Go
// template.
func descriptions() map[config.ItemID]string {
	return map[config.ItemID]string{
		config.ItemConditionalBranch: "each if, else if and final else; an if that error_check counts does not count here",
		config.ItemErrorCheck: "an if without else whose condition is only an error != nil " +
			"(short assignment allowed) and whose body is one return",
		config.ItemSwitchCase:      "each case keyword and default of a switch, type switch or select; case A, B: is 1",
		config.ItemLoop:            "each for, in every form, range included, nested loops too",
		config.ItemNestedLoop:      "one more for each for inside another for of the same function",
		config.ItemLogicalOperator: "each && and ||; ! and bitwise operators do not count",
		config.ItemContextualCoupling: "each distinct type of the module the unit names, embedding included; " +
			"not its own type",
		config.ItemFunctionArgument: "each func literal, function name, func-typed parameter or local, " +
			"or method value passed as a call argument; not the target of go or defer",
		config.ItemFrameworkCoupling: "each distinct third-party package the unit names",
		config.ItemStdlibCoupling:    "each distinct standard-library package the unit names (fmt, net/http)",
		config.ItemLocalVariable:     "each var, const, struct field, := and range name",
	}
}

// defaults is the Go template: one unit per type, limit 7, test
// limit 10, and the template's test and ignore globs.
func defaults() config.Defaults {
	return config.Defaults{
		Unit:      config.UnitType,
		Limit:     7,
		TestLimit: 10,
		Tests:     []string{"**/*_test.go"},
		Exclude:   []string{"**/vendor/**", "**/*.pb.go", "**/*_gen.go"},
		Items:     defaultItems(),
	}
}

// defaultItems are the template's items, one point each, on both sides.
func defaultItems() map[config.ItemID]config.ItemSetting {
	out := map[config.ItemID]config.ItemSetting{}
	for _, id := range []config.ItemID{
		config.ItemConditionalBranch, config.ItemErrorCheck, config.ItemSwitchCase, config.ItemLoop,
		config.ItemLogicalOperator, config.ItemContextualCoupling, config.ItemFunctionArgument,
	} {
		out[id] = config.ItemSetting{Points: 1, AppliesTo: config.SideBoth}
	}
	return out
}

// detectPackages reads the module line of <root>/go.mod. A missing,
// non-regular or oversized file, or a file without a module line, yields no
// prefixes.
func detectPackages(ctx context.Context, root string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	mod, err := readModulePath(root)
	if err != nil || mod == "" {
		return nil, err
	}
	return []string{mod}, nil
}

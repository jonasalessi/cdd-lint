package golang

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// declaredTypes are the package types the nil checks below declare x with.
const declaredTypes = `type Point struct{ X int }

type Counts map[string]int

type Handler func()

type Alias = *int

type Store interface{ Save() }

type Wrapped Store

type Pair[K comparable, V any] map[K]V

type Index Pair[string, int]

func load() *int { return nil }

// x is what a check compares when it declares no x of its own.
var x Store
`

// nilCheck declares x in the parameters, the results or the body of f, and
// compares it with nil in an if that has the error-check shape. imports
// opens the file.
type nilCheck struct {
	imports, params, results, decl string
}

// source is the file of the check.
func (c nilCheck) source() string {
	return pkg(c.imports + fmt.Sprintf("func f(%s) (%s) {\n\t%s\n\tif x != nil {\n\t\treturn\n\t}\n\treturn\n}\n",
		c.params, c.results, c.decl))
}

// runNilCheck measures c with error_check worth more than a branch, so that
// its doubt is listed when the analyzer raises one.
func runNilCheck(t *testing.T, c nilCheck) (doubted bool, branches int) {
	t.Helper()
	res := runGo(t, map[string]string{"app/a.go": c.source(), "app/types.go": pkg(declaredTypes)},
		withPoints(config.ItemErrorCheck, 2))
	_, doubted = uncovered(res, config.ConstructErrorCheck)
	return doubted, countOf(unitNamed(t, res, outsideTypes("app/a.go")), config.ItemConditionalBranch)
}

func TestNilCheckOnANameProvenNotAnErrorIsABranchAndNoDoubt(t *testing.T) {
	for name, c := range map[string]nilCheck{
		"pointer parameter":           {params: "x *int"},
		"slice parameter":             {params: "x []int"},
		"func parameter":              {params: "x func()"},
		"struct of the package":       {params: "x Point"},
		"map type of the package":     {params: "x Counts"},
		"func type of the package":    {params: "x Handler"},
		"alias of a pointer":          {params: "x Alias"},
		"pointer result":              {results: "x *int"},
		"var with a type":             {decl: "var x map[string]int"},
		"address of a literal":        {decl: "x := &Point{}"},
		"composite literal":           {decl: "x := Counts{}"},
		"func literal":                {decl: "x := func() {}"},
		"basic literal":               {decl: `x := "s"`},
		"call of new":                 {decl: "x := new(int)"},
		"call of make":                {decl: "x := make([]int, 0)"},
		"call of recover":             {decl: "x := recover()"},
		"var bound to a func literal": {decl: "var x = func() {}"},
		"type of the function":        {decl: "type local []int\n\tvar x local"},
	} {
		t.Run(name, func(t *testing.T) {
			doubted, branches := runNilCheck(t, c)

			assert.False(t, doubted)
			assert.Equal(t, 1, branches)
		})
	}
}

func TestNilCheckOnANameThatMayBeAnErrorIsADoubt(t *testing.T) {
	for name, c := range map[string]nilCheck{
		"any":                         {params: "x any"},
		"interface of the package":    {params: "x Store"},
		"type defined from a name":    {params: "x Wrapped"},
		"result of a call":            {decl: "x := load()"},
		"interface literal parameter": {params: "x interface{ Save() }"},
		"package var of another file": {},
		"copy of another name":        {params: "y Store", decl: "x := y"},
		"interface of the stdlib":     {imports: "import \"io\"\n\n", params: "x io.Reader"},
		"type defined from a generic": {params: "x Index"},
	} {
		t.Run(name, func(t *testing.T) {
			doubted, branches := runNilCheck(t, c)

			assert.True(t, doubted)
			assert.Equal(t, 1, branches)
		})
	}
}

func TestNilCheckOnATypeOfACycleIsADoubt(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`type A B

type B A

func f(x A) {
	if x != nil {
		return
	}
}
`)}, withPoints(config.ItemErrorCheck, 2))

	_, doubted := uncovered(res, config.ConstructErrorCheck)
	assert.True(t, doubted, "a cycle of type declarations has no form, so x is unproven")
}

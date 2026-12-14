package golang

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// argumentPackages are the packages the arguments below are declared with:
// app, with a func type, a struct, an interface and methods named like the
// fields below, and lib, a package of the module with a func type and a
// client.
var argumentPackages = map[string]string{
	"app/types.go": pkg(`type Handler func()

type Order struct{ ID int }

type Store interface{ Save() }

type Inner struct{}

func (Inner) handle() {}

type Outer struct{ Inner }

type Tag struct{}

func (Tag) ID() int { return 0 }

func (Tag) Name() string { return "" }

func (Tag) Len() int { return 0 }

func run(fs ...any) {}

func load() Order { return Order{} }

type Callback[T any] func(T)

type Mapper[K comparable, V any] func(K) V

type Thunk (func())

func identity[T any](x T) T { return x }

func convert[A, B any](a A) (b B) { return b }
`),
	"lib/lib.go": `package lib

type Handler func()

type Client struct{ Name string }

func (c *Client) Do() {}
`,
}

// argumentsIn measures body beside the argument packages and returns the
// function_argument count of its unit and whether a function_argument doubt
// is listed.
func argumentsIn(t *testing.T, body string) (count int, doubted bool) {
	t.Helper()
	files := map[string]string{"app/a.go": pkg(body)}
	maps.Copy(files, argumentPackages)
	res := runGo(t, files)
	_, doubted = uncovered(res, config.ConstructFunctionArgument)
	return countOf(unitNamed(t, res, outsideTypes("app/a.go")), config.ItemFunctionArgument), doubted
}

// libImport opens a body that names the lib package.
const libImport = "import \"" + testModule + "/lib\"\n\n"

func TestNameProvenToHoldAFunctionIsAFunctionArgument(t *testing.T) {
	for name, body := range map[string]string{
		"local bound to a func literal": "func f() {\n\tg := func() {}\n\trun(g)\n}\n",
		"var bound to a func literal":   "func f() {\n\tvar g = func() {}\n\trun(g)\n}\n",
		"package var of the file":       "var g = func() {}\n\nfunc f() { run(g) }\n",
		"parameter of func type":        "func f(g func(int) int) { run(g) }\n",
		"var of func type":              "func f() {\n\tvar g func()\n\trun(g)\n}\n",
		"named func type":               "func f(h Handler) { run(h) }\n",
		"func type of another package":  libImport + "func f(h lib.Handler) { run(h) }\n",
		"method of another package":     libImport + "func f(c *lib.Client) { run(c.Do) }\n",
		"method expression of another":  libImport + "func f() { run((*lib.Client).Do) }\n",
		"method of a literal":           libImport + "func f() {\n\tc := &lib.Client{}\n\trun(c.Do)\n}\n",
		"method of an interface":        "func f(s Store) { run(s.Save) }\n",
		"method of interface literal":   "func f(s interface{ Save() }) { run(s.Save) }\n",
		"func type in parentheses":      "func f(g (func())) { run(g) }\n",
		"parenthesized package type":    "func f(t Thunk) { run(t) }\n",
		"generic func type":             "func f(c Callback[int]) { run(c) }\n",
		"generic type of two params":    "func f(m Mapper[string, int]) { run(m) }\n",
	} {
		t.Run(name, func(t *testing.T) {
			count, doubted := argumentsIn(t, body)

			assert.Equal(t, 1, count)
			assert.False(t, doubted)
		})
	}
}

func TestFieldOrValueArgumentIsNoFunctionArgumentAndNoDoubt(t *testing.T) {
	for name, body := range map[string]string{
		"field of a proven struct":          "func f(o Order) { run(o.ID) }\n",
		"field of a struct of another":      libImport + "func f(c lib.Client) { run(c.Name) }\n",
		"field of an unknown receiver":      "func f() {\n\to := load()\n\trun(o.ID)\n}\n",
		"field of a nested selector":        "type box struct{ order Order }\n\nfunc f(b box) { run(b.order.ID) }\n",
		"field of an anonymous struct":      "func f() {\n\tfor _, c := range []struct{ handle int }{} {\n\t\trun(c.handle)\n\t}\n}\n",
		"standard-library function":         "import (\n\t\"strings\"\n\t\"unicode\"\n)\n\nfunc f(s string) string { return strings.Map(unicode.ToUpper, s) }\n",
		"method of a standard-library type": "import \"strings\"\n\nfunc f(b *strings.Builder) { run(b.Len) }\n",
		"plain local":                       "func f(n int) { run(n) }\n",
		"field of a struct type literal":    "func f(s struct{ handle int }) { run(s.handle) }\n",
		"type of the file passed to new":    "type point struct{}\n\nfunc f() *point { return new(point) }\n",
		"method of the predeclared error": "type failure struct{}\n\nfunc (failure) Error() string { return \"\" }\n\n" +
			"func f(e error) { run(e.Error) }\n",
		"field embedded from another package": libImport + "type pool struct{}\n\nfunc (pool) Client() {}\n\n" +
			"type session struct{ *lib.Client }\n\nfunc open() session { return session{} }\n\n" +
			"func f() { run(open().Client) }\n",
	} {
		t.Run(name, func(t *testing.T) {
			count, doubted := argumentsIn(t, body)

			assert.Zero(t, count)
			assert.False(t, doubted)
		})
	}
}

func TestPromotedMethodOfAStructThatEmbedsIsADoubt(t *testing.T) {
	count, doubted := argumentsIn(t, "func f(o Outer) { run(o.handle) }\n")

	assert.Zero(t, count)
	assert.True(t, doubted, "the struct embeds a type, so handle may be promoted")
}

func TestSelectorOfAReceiverOfAnUnresolvedTypeIsADoubt(t *testing.T) {
	for name, body := range map[string]string{
		"type of an unresolved internal package": "import \"" + testModule + "/missing\"\n\n" +
			"func f(c *missing.Client) { run(c.Len) }\n",
		"type of a dot import outside the project": "import . \"strings\"\n\nfunc f(b *Builder) { run(b.Len) }\n",
	} {
		t.Run(name, func(t *testing.T) {
			count, doubted := argumentsIn(t, body)

			assert.Zero(t, count)
			assert.True(t, doubted, "the package declares a method Len, and the receiver type is unknown")
		})
	}
}

// onUnix and onWindows open a file of package app built only on that system.
const (
	onUnix    = "//go:build unix\n\n"
	onWindows = "//go:build windows\n\n"
)

func TestFuncTypeDeclaredPerBuildCountsOnlyWhenItsFormsAgree(t *testing.T) {
	const funcType, interfaceType = "type handler func()", "type handler interface{ Serve() }"
	for name, c := range map[string]struct {
		unixDecl, windowsDecl string
		want                  int
	}{
		"func type on both builds":       {unixDecl: funcType, windowsDecl: funcType, want: 1},
		"interface on the unix build":    {unixDecl: interfaceType, windowsDecl: funcType, want: 0},
		"interface on the windows build": {unixDecl: funcType, windowsDecl: interfaceType, want: 0},
		"variable on the windows build":  {unixDecl: funcType, windowsDecl: "var handler = 0", want: 1},
	} {
		t.Run(name, func(t *testing.T) {
			res := runGo(t, map[string]string{
				"app/handler_unix.go":    onUnix + pkg(c.unixDecl+"\n"),
				"app/handler_windows.go": onWindows + pkg(c.windowsDecl+"\n"),
				"app/serve_unix.go":      onUnix + pkg("func run(fs ...any) {}\n\nfunc f(h handler) { run(h) }\n"),
			})

			u := unitNamed(t, res, outsideTypes("app/serve_unix.go"))
			assert.Equal(t, c.want, countOf(u, config.ItemFunctionArgument))
		})
	}
}

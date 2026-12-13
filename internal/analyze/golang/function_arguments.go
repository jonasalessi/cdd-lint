package golang

import (
	"go/ast"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// argumentKind is what a call argument is, as far as the syntax and the
// project table can tell.
type argumentKind int

const (
	argValue argumentKind = iota
	argFunction
	argDoubt
)

// functionArguments counts each function passed as a call argument, at the
// argument: a func literal, the name of a project function, a name whose
// declaration proves it holds a function, and a method value whose receiver
// type the syntax proves. The target of `go` and `defer` is the function
// called, not an argument, so it does not count. A selector that may be a
// method value of the package but whose receiver type is unknown is a doubt.
type functionArguments struct {
	rec     *recorder
	names   *names
	methods *methodIndex
}

// visit counts the function arguments of a call.
func (f *functionArguments) visit(n ast.Node, _ ancestry) {
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return
	}
	for _, arg := range call.Args {
		f.argument(arg)
	}
}

// argument counts one argument when it is a function.
func (f *functionArguments) argument(arg ast.Expr) {
	switch f.classify(unwrapArgument(arg)) {
	case argFunction:
		f.rec.count(config.ItemFunctionArgument, arg)
		f.rec.sight(config.ConstructFunctionArgument, arg.Pos())
	case argDoubt:
		f.rec.doubt(methodValueDoubt(arg), arg.Pos())
	}
}

// classify tells a function argument from a value.
func (f *functionArguments) classify(arg ast.Expr) argumentKind {
	switch a := arg.(type) {
	case *ast.FuncLit:
		return argFunction
	case *ast.Ident:
		return asArgument(f.names.ident(a).kind == symFunction || holdsFunction(a, typeForms{names: f.names}))
	case *ast.SelectorExpr:
		return f.selector(a)
	}
	return argValue
}

// selector classifies `pkg.Func` and `x.Method`.
func (f *functionArguments) selector(sel *ast.SelectorExpr) argumentKind {
	if sym, ok := f.names.qualified(sel); ok {
		return asArgument(sym.kind == symFunction)
	}
	return f.methodIndex().classify(sel)
}

// methodIndex returns the method index of the package, built on first use.
func (f *functionArguments) methodIndex() *methodIndex {
	if f.methods == nil {
		f.methods = newMethodIndex(f.names)
	}
	return f.methods
}

// asArgument maps a proof that the argument is a function.
func asArgument(isFunction bool) argumentKind {
	if isFunction {
		return argFunction
	}
	return argValue
}

// unwrapArgument removes parentheses and the type arguments of a generic
// function instantiation.
func unwrapArgument(arg ast.Expr) ast.Expr {
	for {
		switch a := arg.(type) {
		case *ast.ParenExpr:
			arg = a.X
		case *ast.IndexExpr:
			arg = a.X
		case *ast.IndexListExpr:
			arg = a.X
		default:
			return arg
		}
	}
}

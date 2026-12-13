package golang

import (
	"go/ast"
	"go/token"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// receiverKind is what the syntax proves about the type of the value that a
// selector reads.
type receiverKind int

const (
	receiverUnknown receiverKind = iota
	// receiverProject is a value of a type of the project or of a type
	// literal.
	receiverProject
	// receiverOutside is a value of a type of the standard library, of a
	// third party or of the language, which has no project method.
	receiverOutside
)

// receiver is the proven type of x in `x.M`: its table key, zero for a type
// that is not top-level, and its form.
type receiver struct {
	kind receiverKind
	key  analyze.UnitKey
	form typeForm
}

// receivers proves the type of the value that a selector reads.
type receivers struct {
	names *names
	forms typeForms
}

// of returns the type of x: x itself when it names a type, as in a method
// expression, or the type of the name x is declared with or bound to.
func (r receivers) of(x ast.Expr) receiver {
	x = unwrapValue(x)
	if named := r.typeNamed(x); named.kind != receiverUnknown {
		return named
	}
	if id, ok := x.(*ast.Ident); ok {
		return r.typeNamed(declaredTypeOf(id))
	}
	return receiver{}
}

// typeNamed returns the type a type expression names, under its pointers
// and type arguments.
func (r receivers) typeNamed(expr ast.Expr) receiver {
	switch t := baseType(expr).(type) {
	case *ast.Ident:
		return r.ident(t)
	case *ast.SelectorExpr:
		return r.qualified(t)
	case *ast.StructType, *ast.InterfaceType:
		return receiver{kind: receiverProject, form: syntacticForm(t)}
	}
	return receiver{}
}

// ident returns the type a name names: a type of the file, of the package or
// of a dot import, or a predeclared type.
func (r receivers) ident(id *ast.Ident) receiver {
	if id.Obj != nil {
		return r.declaredInFile(id)
	}
	sym := r.names.ident(id)
	switch {
	case sym.kind == symType:
		return receiver{kind: receiverProject, key: sym.projectKey(id.Name), form: r.forms.of(id)}
	case sym.kind == symUnknown && predeclaredForms[id.Name] != formUnknown:
		return receiver{kind: receiverOutside}
	}
	return receiver{}
}

// declaredInFile returns the type a name declared in the file names. A type
// declared in a function has no table key, and a value names no type.
func (r receivers) declaredInFile(id *ast.Ident) receiver {
	spec, ok := id.Obj.Decl.(*ast.TypeSpec)
	if !ok {
		return receiver{}
	}
	out := receiver{kind: receiverProject, form: r.forms.of(id)}
	if r.names.topLevel[spec] {
		out.key = analyze.UnitKey{Scope: r.names.scope, Name: id.Name}
	}
	return out
}

// qualified returns the type `pkg.Name` names. A name of a package outside
// the project is outside whatever it is.
func (r receivers) qualified(sel *ast.SelectorExpr) receiver {
	sym, ok := r.names.qualified(sel)
	switch {
	case !ok:
		return receiver{}
	case sym.kind == symType:
		return receiver{kind: receiverProject, key: sym.projectKey(sel.Sel.Name), form: r.forms.of(sel)}
	case sym.kind == symStdlib, sym.kind == symThirdParty:
		return receiver{kind: receiverOutside}
	}
	return receiver{}
}

// declaredTypeOf returns the type id is declared with, or the type of the
// composite literal it is bound to.
func declaredTypeOf(id *ast.Ident) ast.Expr {
	b := declaredBinding(id)
	if b.declaredType != nil {
		return b.declaredType
	}
	return literalType(b.value)
}

// literalType returns the type of a composite literal or of its address.
func literalType(value ast.Expr) ast.Expr {
	if addr, ok := value.(*ast.UnaryExpr); ok && addr.Op == token.AND {
		value = addr.X
	}
	if lit, ok := value.(*ast.CompositeLit); ok {
		return lit.Type
	}
	return nil
}

// unwrapValue removes the parentheses and the dereferences around a value,
// as in `(*T).M` and `(*p).M`.
func unwrapValue(x ast.Expr) ast.Expr {
	for {
		switch e := x.(type) {
		case *ast.ParenExpr:
			x = e.X
		case *ast.StarExpr:
			x = e.X
		default:
			return x
		}
	}
}

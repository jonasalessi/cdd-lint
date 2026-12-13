package typescript

import (
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// The Ref of a table entry is language-defined. For a type it is the type
// kind; for a constant that provably holds no function it is constValueRef;
// for a re-export it is "<specifier>#<exported name>", where an empty
// specifier is the file itself and the name namespaceName stands for the
// whole module.
const (
	constValueRef = "value"
	// functionAliasRef is the Ref of a type alias of a function type.
	functionAliasRef = "function_alias"
	refSeparator     = "#"
)

// declRef is the Ref of a top-level declaration.
func declRef(d topDecl) string {
	switch {
	case d.functionAlias:
		return functionAliasRef
	case d.kind == analyze.DeclType:
		return d.typeKind
	case d.binding.kind == bindingValue:
		return constValueRef
	default:
		return ""
	}
}

// reexportRef encodes the target of a re-export.
func reexportRef(specifier, name string) string {
	return specifier + refSeparator + name
}

// parseReexportRef splits a re-export Ref. The name never holds the
// separator, so the last one splits.
func parseReexportRef(ref string) (specifier, name string) {
	i := strings.LastIndex(ref, refSeparator)
	if i < 0 {
		return ref, namespaceName
	}
	return ref[:i], ref[i+1:]
}

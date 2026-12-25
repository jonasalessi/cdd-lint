package golang

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"strconv"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// source is one parsed file plus what Collect learned about its place in the
// project. Resolve reads it back from analyze.Facts.Private.
type source struct {
	fset *token.FileSet
	file *ast.File
	// scope is the import path of the file's package, the scope of its
	// declarations in the project table.
	scope     string
	internal  internalPaths
	generated bool
	// buildIgnored is set when the build constraint of the file requires
	// the ignore tag.
	buildIgnored bool
}

// parseSource parses one file. A full parse resolves identifiers and keeps
// the comments that mark a generated file; a declaration-only parse skips
// both, since only the top-level names are read.
func parseSource(in analyze.CollectInput) (*source, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, in.Path, in.Src, parseMode(in.Full))
	if err != nil {
		return nil, err
	}
	header := in.Src[:fset.Position(file.Package).Offset]
	return &source{
		fset: fset, file: file, generated: in.Full && ast.IsGenerated(file), buildIgnored: buildIgnored(header),
	}, nil
}

// parseMode is the go/parser mode of a full or a declaration-only parse.
func parseMode(full bool) parser.Mode {
	if full {
		return parser.ParseComments
	}
	return parser.SkipObjectResolution
}

// isGeneratedHeader reports whether head holds a valid Go package clause
// preceded by the standard generated-file comment.
func isGeneratedHeader(path string, head []byte) bool {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(
		fset, path, head,
		parser.ParseComments|parser.PackageClauseOnly|parser.SkipObjectResolution,
	)
	if err != nil {
		return false
	}
	return ast.IsGenerated(file)
}

// syntaxWarning names the position of the first error go/parser reported,
// falling back to 1:1 when the error carries no position.
func syntaxWarning(err error) string {
	line, col := 1, 1
	var list scanner.ErrorList
	if errors.As(err, &list) && len(list) > 0 && list[0].Pos.IsValid() {
		line, col = list[0].Pos.Line, list[0].Pos.Column
	}
	return treesitter.SyntaxError + " at " + strconv.Itoa(line) + ":" + strconv.Itoa(col)
}

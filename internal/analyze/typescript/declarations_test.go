package typescript

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// declarationFile holds what a declaration file declares, and what it must
// not declare in the file: the body of an ambient module and of
// `declare global`.
const declarationFile = `declare class Client {}
export declare function connect(url: string): Client;
export function overload(): void;
export interface Options {}
export type Mode = "a" | "b";
export declare const enum Level { Low }
declare const VERSION: string;
export declare namespace API { interface User {} }
declare module "untyped" { export interface Hidden {} }
declare global { interface Window { app: Client } }
export default function main(): void;
`

// declaredKinds collects src at path for its declarations only and
// returns the kind of each name it declares.
func declaredKinds(t *testing.T, path, src string) map[string]analyze.DeclKind {
	t.Helper()
	a := NewAnalyzer(analyze.Options{Root: t.TempDir()})
	defer func() { require.NoError(t, a.(io.Closer).Close()) }()
	facts, err := a.Collect(t.Context(), analyze.CollectInput{Path: path, Src: []byte(src)})
	require.NoError(t, err)
	require.Empty(t, facts.Warnings)
	out := map[string]analyze.DeclKind{}
	for _, d := range facts.Declarations {
		out[d.Name] = d.Kind
	}
	return out
}

func TestDeclarationFilesDeclareTheirTypesFunctionsAndNamespaces(t *testing.T) {
	want := map[string]analyze.DeclKind{
		"Client": analyze.DeclType, "connect": analyze.DeclFunction, "overload": analyze.DeclFunction,
		"Options": analyze.DeclType, "Mode": analyze.DeclType, "Level": analyze.DeclType,
		"VERSION": analyze.DeclConstant, "API": analyze.DeclConstant, "main": analyze.DeclFunction,
		exportDefault: analyze.DeclReexport,
	}
	for _, path := range []string{"src/x.d.ts", "src/x.d.mts", "src/x.d.cts"} {
		assert.Equal(t, want, declaredKinds(t, path, declarationFile), path)
	}
}

func TestCommentBetweenDeclaratorsHidesNoName(t *testing.T) {
	got := declaredKinds(t, "src/a.ts", "export const a = 1, /* then */ b = () => 2;\n")
	assert.Equal(t, map[string]analyze.DeclKind{"a": analyze.DeclConstant, "b": analyze.DeclFunction}, got)
}

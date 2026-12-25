package typescript

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestExportDefaultNewlineIsMeasuredInFileAndTypeModes(t *testing.T) {
	src := "export\ndefault class Q {\n  f(x: number) {\n    if (x) return 1;\n    return 2;\n  }\n}\n"

	fileRun := measure(t, config.UnitFile, map[string]string{"src/a.ts": src})
	require.Empty(t, fileRun.result.Warnings)
	fu := fileRun.unit(t, "src/a.ts")
	assert.Equal(t, []int{1, 1}, []int{fu.Line, fu.Col})
	assert.Equal(t, 1, count(fu, config.ItemConditionalBranch))
	assert.Equal(t, [][4]int{{4, 5, 4, 7}}, spansOf(fu, config.ItemConditionalBranch))

	typeRun := measure(t, config.UnitType, map[string]string{"src/a.ts": src})
	require.Empty(t, typeRun.result.Warnings)
	assert.False(t, typeRun.hasUnit(outsideTypes("src/a.ts")))
	tu := typeRun.unit(t, "Q")
	assert.Equal(t, unitClass, tu.Kind)
	assert.Equal(t, []int{2, 9}, []int{tu.Line, tu.Col})
	assert.Equal(t, 1, count(tu, config.ItemConditionalBranch))
	assert.Equal(t, [][4]int{{4, 5, 4, 7}}, spansOf(tu, config.ItemConditionalBranch))
}

func TestExportDefaultNewlineFormsAreMeasured(t *testing.T) {
	cases := []struct {
		name  string
		path  string
		mode  config.UnitMode
		src   string
		unit  string
		line  int
		col   int
		item  config.ItemID
		spans [][4]int
	}{
		{
			name:  "default function",
			path:  "src/a.ts",
			mode:  config.UnitFile,
			src:   "export\ndefault function q(x: boolean) {\n  if (x) return 1;\n  return 2;\n}\n",
			unit:  "src/a.ts",
			line:  1,
			col:   1,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{3, 3, 3, 5}},
		},
		{
			name: "default primitive expression",
			path: "src/a.ts",
			mode: config.UnitFile,
			src:  "export\ndefault 1;\n",
			unit: "src/a.ts",
			line: 1,
			col:  1,
		},
		{
			name:  "default arrow function",
			path:  "src/a.ts",
			mode:  config.UnitFile,
			src:   "export\ndefault (x: number) => (x > 0 ? x : 0);\n",
			unit:  "src/a.ts",
			line:  1,
			col:   1,
			item:  config.ItemConditionalExpression,
			spans: [][4]int{{2, 25, 2, 38}},
		},
		{
			name:  "default object literal",
			path:  "src/a.ts",
			mode:  config.UnitFile,
			src:   "export\ndefault { a: true ? 1 : 2 };\n",
			unit:  "src/a.ts",
			line:  1,
			col:   1,
			item:  config.ItemConditionalExpression,
			spans: [][4]int{{2, 14, 2, 26}},
		},
		{
			name:  "default abstract class in type mode",
			path:  "src/a.ts",
			mode:  config.UnitType,
			src:   "export\ndefault abstract class Q {\n  f(x: number) { if (x) return 1; return 2; }\n}\n",
			unit:  "Q",
			line:  2,
			col:   9,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{3, 18, 3, 20}},
		},
		{
			name:  "default async function",
			path:  "src/a.ts",
			mode:  config.UnitFile,
			src:   "export\ndefault async function q(x: number) {\n  if (x) return 1;\n  return 2;\n}\n",
			unit:  "src/a.ts",
			line:  1,
			col:   1,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{3, 3, 3, 5}},
		},
		{
			name:  "anonymous default class",
			path:  "src/a.ts",
			mode:  config.UnitType,
			src:   "export\ndefault class {\n  f(x: number) { if (x) return 1; return 2; }\n}\n",
			unit:  outsideTypes("src/a.ts"),
			line:  1,
			col:   1,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{3, 18, 3, 20}},
		},
		{
			name:  "anonymous default function",
			path:  "src/a.ts",
			mode:  config.UnitType,
			src:   "export\ndefault function(x: number) {\n  if (x) return 1;\n  return 2;\n}\n",
			unit:  outsideTypes("src/a.ts"),
			line:  1,
			col:   1,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{3, 3, 3, 5}},
		},
		{
			name:  "line comment between export and default",
			path:  "src/a.ts",
			mode:  config.UnitType,
			src:   "export // comment\ndefault class Q {\n  f(x: number) { if (x) return 1; return 2; }\n}\n",
			unit:  "Q",
			line:  2,
			col:   9,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{3, 18, 3, 20}},
		},
		{
			name:  "block comment before newline",
			path:  "src/a.ts",
			mode:  config.UnitType,
			src:   "export /* comment */\ndefault class Q {\n  f(x: number) { if (x) return 1; return 2; }\n}\n",
			unit:  "Q",
			line:  2,
			col:   9,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{3, 18, 3, 20}},
		},
		{
			name:  "blank line between export and default",
			path:  "src/a.ts",
			mode:  config.UnitType,
			src:   "export\n\ndefault class Q {\n  f(x: number) { if (x) return 1; return 2; }\n}\n",
			unit:  "Q",
			line:  3,
			col:   9,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{4, 18, 4, 20}},
		},
		{
			name:  "CRLF line ending",
			path:  "src/a.ts",
			mode:  config.UnitType,
			src:   "export\r\ndefault class Q {\r\n  f(x: number) { if (x) return 1; return 2; }\r\n}\r\n",
			unit:  "Q",
			line:  2,
			col:   9,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{3, 18, 3, 20}},
		},
		{
			name:  "bare CR line ending",
			path:  "src/a.ts",
			mode:  config.UnitType,
			src:   "export\rdefault class Q { f(x: number) { if (x) return 1; return 2; } }\n",
			unit:  "Q",
			line:  1,
			col:   16,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{1, 41, 1, 43}},
		},
		{
			name:  "UTF-8 multibyte comment between export and default",
			path:  "src/a.ts",
			mode:  config.UnitType,
			src:   "export // café 日本語\ndefault class Q {\n  f(x: number) { if (x) return 1; return 2; }\n}\n",
			unit:  "Q",
			line:  2,
			col:   9,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{3, 18, 3, 20}},
		},
		{
			name:  "tsx file",
			path:  "src/a.tsx",
			mode:  config.UnitFile,
			src:   "export\ndefault function App({ ok }: { ok: boolean }) {\n  return <div>{ok ? 1 : 2}</div>;\n}\n",
			unit:  "src/a.tsx",
			line:  1,
			col:   1,
			item:  config.ItemConditionalExpression,
			spans: [][4]int{{3, 16, 3, 26}},
		},
		{
			name:  "multiline block comment between export and default",
			path:  "src/a.ts",
			mode:  config.UnitType,
			src:   "export /* line 1\nline 2 */\ndefault class Q {\n  f(x: number) { if (x) return 1; return 2; }\n}\n",
			unit:  "Q",
			line:  3,
			col:   9,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{4, 18, 4, 20}},
		},
		{
			name: "default new expression",
			path: "src/a.ts",
			mode: config.UnitFile,
			src:  "class Box {}\nexport\ndefault new Box();\n",
			unit: "src/a.ts",
			line: 1,
			col:  1,
		},
		{
			name:  "two gaps sharing an original line",
			path:  "src/a.ts",
			mode:  config.UnitType,
			src:   "export\nconst a = 1; export\ndefault class Q {\n  f(x: number) { if (x) return 1; return 2; }\n}\n",
			unit:  "Q",
			line:  3,
			col:   9,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{4, 18, 4, 20}},
		},
		{
			name: "declare module and multiple gaps in one file",
			path: "src/a.ts",
			mode: config.UnitType,
			src: "declare module \"m\" {\n" +
				"  export\n" +
				"  default class M {}\n" +
				"}\n" +
				"export\n" +
				"const a = 1;\n" +
				"export\n" +
				"default class Q {\n" +
				"  f(x: number) { if (x) return 1; return 2; }\n" +
				"}\n",
			unit:  "Q",
			line:  8,
			col:   9,
			item:  config.ItemConditionalBranch,
			spans: [][4]int{{9, 18, 9, 20}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := measure(t, tc.mode, map[string]string{tc.path: tc.src})
			require.Empty(t, r.result.Warnings)
			u := r.unit(t, tc.unit)
			assert.Equal(t, []int{tc.line, tc.col}, []int{u.Line, u.Col})
			if tc.item != "" {
				assert.Equal(t, len(tc.spans), count(u, tc.item))
				assert.Equal(t, tc.spans, spansOf(u, tc.item))
			}
		})
	}
}

func TestExportNewlineSilentMisparseSiblings(t *testing.T) {
	t.Run("export newline class creates no outside-types unit", func(t *testing.T) {
		r := measure(t, config.UnitType, map[string]string{
			"src/a.ts": "export\nclass Q {\n  f(x: number) { if (x) return 1; return 2; }\n}\n",
		})
		require.Empty(t, r.result.Warnings)
		assert.False(t, r.hasUnit(outsideTypes("src/a.ts")))
		u := r.unit(t, "Q")
		assert.Equal(t, []int{2, 1}, []int{u.Line, u.Col})
		assert.Equal(t, 1, count(u, config.ItemConditionalBranch))
	})

	t.Run("export newline default newline class resolves default coupling", func(t *testing.T) {
		r := measure(t, config.UnitType, map[string]string{
			"src/q.ts": "export\ndefault\nclass Q {}\n",
			"src/a.ts": "import Q from \"./q\";\nexport function f(q: Q) { return q; }\n",
		})
		require.Empty(t, r.result.Warnings)
		assert.False(t, r.hasUnit(outsideTypes("src/q.ts")))
		assert.Equal(t, []int{3, 1}, []int{r.unit(t, "Q").Line, r.unit(t, "Q").Col})
		assert.Equal(t, 1, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling))
		_, doubted := r.uncovered(config.ConstructUnresolvedImport)
		assert.False(t, doubted)
	})

	t.Run("export newline default identifier resolves default coupling", func(t *testing.T) {
		r := measure(t, config.UnitType, map[string]string{
			"src/q.ts": "class Q {}\nexport\ndefault Q;\n",
			"src/a.ts": "import Q from \"./q\";\nexport function f(q: Q) { return q; }\n",
		})
		require.Empty(t, r.result.Warnings)
		assert.Equal(t, 1, count(r.unit(t, outsideTypes("src/a.ts")), config.ItemContextualCoupling))
		_, doubted := r.uncovered(config.ConstructUnresolvedImport)
		assert.False(t, doubted)
	})

	t.Run("export newline default array and parenthesized expression", func(t *testing.T) {
		r := measure(t, config.UnitType, map[string]string{
			"src/arr.ts": "export\ndefault [true ? 1 : 2];\n",
			"src/par.ts": "export\ndefault (true ? 1 : 2);\n",
			"src/a.ts": "import arr from \"./arr\";\nimport par from \"./par\";\n" +
				"export function f() { return [arr, par]; }\n",
		})
		require.Empty(t, r.result.Warnings)
		assert.Equal(t, 1, count(r.unit(t, outsideTypes("src/arr.ts")), config.ItemConditionalExpression))
		assert.Equal(t, 1, count(r.unit(t, outsideTypes("src/par.ts")), config.ItemConditionalExpression))
		_, doubted := r.uncovered(config.ConstructUnresolvedImport)
		assert.False(t, doubted)
	})
}

func TestExportNewlineGuardRails(t *testing.T) {
	t.Run("semicolon after export remains a syntax error", func(t *testing.T) {
		a := newTestAnalyzer(t, t.TempDir())
		facts, err := a.Collect(t.Context(), analyze.CollectInput{
			Path: "src/a.ts",
			Src:  []byte("export;\ndefault class Q {}\n"),
			Full: true,
		})
		require.NoError(t, err)
		require.Len(t, facts.Warnings, 1)
		assert.Contains(t, facts.Warnings[0], "syntax error at")
		assert.Empty(t, facts.Declarations)
	})

	t.Run("genuine syntax error later keeps original warning", func(t *testing.T) {
		a := newTestAnalyzer(t, t.TempDir())
		facts, err := a.Collect(t.Context(), analyze.CollectInput{
			Path: "src/a.ts",
			Src:  []byte("export\ndefault class Q { f(x: number) { if (x) return 1; } }\nclass Broken { f( }\n"),
			Full: true,
		})
		require.NoError(t, err)
		require.Len(t, facts.Warnings, 1)
		assert.Equal(t, "syntax error at 2:1", facts.Warnings[0])
		assert.Empty(t, facts.Declarations)
	})

	t.Run("export newline inside string and template literals is untouched", func(t *testing.T) {
		src := "const a = \"export\\ndefault\";\nconst b = `export\ndefault`;\n" +
			"export function f(x: boolean) { return x ? a : b; }\n"
		r := measure(t, config.UnitFile, map[string]string{"src/a.ts": src})
		require.Empty(t, r.result.Warnings)
		u := r.unit(t, "src/a.ts")
		assert.Equal(t, 1, count(u, config.ItemConditionalExpression))
		assert.Equal(t, [][4]int{{4, 40, 4, 49}}, spansOf(u, config.ItemConditionalExpression))
	})

	t.Run("canceled reparse leaves first tree open and source untouched", func(t *testing.T) {
		g := sharedGrammars().plain
		parser := ts.NewParser()
		t.Cleanup(parser.Close)
		require.NoError(t, parser.SetLanguage(g.lang))
		orig := "export\ndefault class Q {}\n"
		src := []byte(orig)
		first := parser.Parse(src, nil)
		t.Cleanup(first.Close)
		require.True(t, first.RootNode().HasError())

		stopped := func([]byte) (*ts.Tree, error) { return nil, context.Canceled }
		tree, err := reparseExportNewlines(g, first, src, stopped)
		require.ErrorIs(t, err, context.Canceled)
		assert.Nil(t, tree)
		assert.Equal(t, orig, string(src))
		assert.True(t, first.RootNode().HasError())
	})
}

func TestParseFilePropagatesReparseDeadlineError(t *testing.T) {
	a := newTestAnalyzer(t, t.TempDir()).(*analyzer)
	src := []byte("export\ndefault class Q {}\n")
	calls := 0
	run := func(ctx context.Context, g *grammar, s []byte) (*ts.Tree, error) {
		calls++
		if calls == 1 {
			return a.parse(ctx, g, s)
		}
		return nil, context.DeadlineExceeded
	}
	tree, err := parseFile(t.Context(), a.grammars.plain, src, run)
	require.Error(t, err)
	assert.NotErrorIs(t, err, context.DeadlineExceeded)
	assert.Nil(t, tree)
	assert.Equal(t, 2, calls)
}

func TestFileParseErrorDistinguishesCallerAndFileBudgets(t *testing.T) {
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, fileParseError(canceled, treesitter.ParseBudget, context.DeadlineExceeded), context.Canceled)

	require.ErrorIs(t, fileParseError(t.Context(), time.Second, context.DeadlineExceeded), context.DeadlineExceeded)

	ownBudgetErr := fileParseError(t.Context(), treesitter.ParseBudget, context.DeadlineExceeded)
	require.Error(t, ownBudgetErr)
	require.NotErrorIs(t, ownBudgetErr, context.DeadlineExceeded)

	otherErr := errors.New("boom")
	require.ErrorIs(t, fileParseError(t.Context(), treesitter.ParseBudget, otherErr), otherErr)
}

func TestGapScannerAndMultiRoundReparse(t *testing.T) {
	assert.False(t, (&gapScanner{gap: []byte(";\n")}).valid())
	assert.False(t, (&gapScanner{gap: []byte("/* unclosed\n")}).valid())
	assert.False(t, (&gapScanner{gap: []byte("   ")}).valid())
	assert.True(t, (&gapScanner{gap: []byte(" /* a\nb */ // c\n ")}).valid())
	assert.Empty(t, appendGapIfValid(nil, []byte(";\n"), 0, 2))
	assert.Empty(t, appendGapIfValid(nil, []byte("\n"), 1, 1))

	g := sharedGrammars().plain
	parser := ts.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(g.lang))

	src := []byte("export\ndefault class A {}\nexport\ndefault class B {}\n")
	first := parser.Parse([]byte("export\ndefault class A {}\n"), nil)
	t.Cleanup(first.Close)

	calls := 0
	tree, err := reparseExportNewlines(g, first, src, func(patched []byte) (*ts.Tree, error) {
		calls++
		if calls == 1 {
			partial := []byte("export default class A {}\nexport\ndefault class B {}\n")
			return parser.Parse(partial, nil), nil
		}
		return parser.Parse(patched, nil), nil
	})
	require.NoError(t, err)
	assert.Equal(t, 2, calls)
	require.NotNil(t, tree)
	t.Cleanup(tree.Close)
	assert.False(t, tree.RootNode().HasError())
}

func spansOf(u analyze.UnitReport, item config.ItemID) [][4]int {
	occs := occurrencesOf(u, item)
	out := make([][4]int, len(occs))
	for i, o := range occs {
		out[i] = [4]int{o.Line, o.Col, o.EndLine, o.EndCol}
	}
	return out
}

# Analyzer layout

An analyzer implements `analyze.Analyzer` and is registered by setting
`NewAnalyzer` on the language's line in `internal/languages/languages.go`.
The contract is in `internal/analyze/analyze.go`. Each worker builds its
own analyzer; a language whose analyzers share what they read from the
project, as TypeScript shares its `tsconfig.json`, also sets `NewRun`,
which reads it once per run and returns the constructor the workers use.

## The two steps

An analyzer reads each file in two steps. It never reads the
configuration: points, sides, limits and enforcement belong to the core.

1. **`Collect(ctx, CollectInput) (Facts, error)`** reads one file. It runs
   per file, in parallel.
   - `Facts.Declarations` are the top-level declarations of the file:
     types, functions and module-level constants, plus TypeScript
     re-exports. The core puts them in the project table of the language,
     or in the table the language shares with others
     (`LanguageSpec.SharedTable`, set by Java and Kotlin).
   - `Facts.MemberOwners` are the types, maybe declared in another file,
     that this file adds members to (Go receivers).
   - `Facts.Private` holds the language's own facts for `Resolve`: the
     occurrences that need no table, the references by name, the call
     arguments that may be functions, and the sightings.
   - With `CollectInput.Full` false, the core needs only the declarations
     and the member owners. This is the declaration-only pass of a
     narrowed run, so it must stay cheap.
2. **`Resolve(ctx, Facts, ResolveContext) (FileResult, error)`** turns the
   facts of one fully collected file into units. It looks up names in
   `ResolveContext.Table` with the scope rules of the language, groups the
   code into units by `ResolveContext.Mode` (`type` or `file`), and
   returns the units, the sightings and the doubts.
   - `ctx` carries the deadline of the run or, when that deadline passed
     while files were being collected, one a tenth of the timeout later.
     Every loop whose length the project decides, such as following
     re-exports, imports or type names, stops looking up once `ctx` ends,
     and `Resolve` then returns the error of `ctx` and no result. The core
     reports the file as not analyzed and the run as partial.
   - `Unit.Sightings` and `Unit.Doubts` are the ones of the unit's code.
     The report lists them only when it reports the unit, so a narrowed
     run lists what a full run lists for the same units. An analyzer whose
     units can span files (Go) must put them there.
   - `FileResult.Sightings` and `FileResult.Doubts` belong to no unit,
     such as an unresolved import. They are listed when the file is in
     scope. An analyzer whose units never span files may put all of its
     own there.

The core builds the table, decides which files get a full `Collect`,
attaches member fragments (`Unit.AttachTo`) to their unit, keeps one
occurrence per coupling key (`Occurrence.Key`), drops the occurrences that
an item supersedes (`Occurrence.SupersededBy`, used by Go `error_check`),
and applies points, sides and limits. The core knows no language: each
language defines its scope keys and its resolution rules.

An analyzer is used by one goroutine at a time. One that holds native
resources, such as a tree-sitter parser, also implements `io.Closer`.

## What every package has

There is no fixed file list. Each language package splits its rules by
family, and the families differ by language. These files are common:

| File | Holds |
| --- | --- |
| `spec.go` | The `config.LanguageSpec`: items, `Covers`, `Descriptions` and `Defaults`. With `vocabulary.go` and `stdlib.go`, the only place where ids are spelled out. |
| `analyzer.go` | The `Analyzer` type, its constructor, `Collect` and `Resolve`. |
| `units.go` | How top-level declarations become units and declarations. |
| `imports.go` | How an import binds names. |
| `parser.go` | Tree-sitter analyzers only: the grammar and its node-kind table. The literal check skips it, because a grammar node such as `switch_case` can share its name with an id. |
| `stdlib.go` | The standard-library rules. Java uses the one in `internal/analyze/internal/jvm/`; see [stdlib-classification.md](stdlib-classification.md). |

## TypeScript: `internal/analyze/typescript`

The package holds both steps. `facts.go` defines `fileFacts`, which is
`Facts.Private`: the module scope (imports, declarations, order), and one
segment per top-level statement with its occurrences and its unresolved
references, arguments and parents.

- **Collect side:** `toplevel.go` (top-level statements),
  `declarations.go` (module-level names and table entries), `imports.go`,
  `exports.go`, `export_lists.go` (export lines without code),
  `collector.go` (the walk, which dispatches to the rule types),
  `place.go` (the frames of the nodes around the one visited),
  `handlers.go` (node kind to rule), `ledger.go` (count, sight and doubt,
  shared with Resolve), and one rule type per family: `branches.go`,
  `loops.go`, `operators.go`, `arguments.go`, `pending_arguments.go`
  (argument names classified after shadowing), `bindings.go`, `locals.go`,
  `scopes.go`, `sweep.go` (local names looked up after the walk),
  `references.go`, `heritage.go`, `pending.go` (mentions settled after
  shadowing).
- **Resolve side:** `resolve.go` (the file resolver), `module_names.go`
  (module-level name lookup), `coupling.go`, `argument_names.go`,
  `symbols.go`, `modules.go`, `exported.go` (re-exports), `export_memo.go`
  (each re-exported name resolved once, cycles cut), `star_modules.go`
  (the distinct `export *` modules of a file), `filenames.go`,
  `tsconfig.go`, `jsonc.go`.
- **Shared:** `argument_verdict.go` (count, doubt or nothing for a name
  argument), `declref.go` (the `Declaration.Ref` encoding), `fields.go`
  (grammar field ids).

## Java and Kotlin: `internal/analyze/java`, `internal/analyze/kotlin`, `internal/analyze/internal/jvm`

The two language packages hold `Collect`. Their `Resolve` is one call to
`jvm.Resolve` with the language's `jvm.Platform`.

- `collector.go` is the rule table: node kind to rule. It wraps
  `jvm.Recorder`. `frame.go` is what the walk keeps of each node around
  the one visited.
- One file per rule family: `branches.go`, `loops.go`, `exceptions.go`,
  `arguments.go`, `references.go`, `heritage.go`, `bindings.go`. Java adds
  `conditions.go` (`&&`, `||`) and `variables.go` (`local_variable`).
  Kotlin adds `operators.go` (`&&`, `||`, `?.`, `?:`) and `stdlib.go`
  (Kotlin default imports); its `local_variable` rules are in
  `bindings.go`.
- `units.go` splits the top-level nodes into segments and declarations.

`internal/analyze/internal/jvm` holds the facts and the table work that
both languages share:

| File | Holds |
| --- | --- |
| `facts.go` | `File` (the `Facts.Private` of both languages), `Segment`, `Ref`, `Import`, `Names`. |
| `resolve.go` | `Resolve`. |
| `scope.go` | Name lookup in the order of the compiler, and shadowing. |
| `import_index.go` | The type imports of a file, by the name they bind. |
| `units.go` | Grouping into units by mode, and `(outside types)`. |
| `measure.go` | Coupling, keyed occurrences, inheritance. |
| `imports.go` | The unresolved-import doubt and the static-member sighting. |
| `target.go`, `platform.go` | What a name resolves to; the per-language hooks. |
| `recorder.go` | Count, add, sight and reference helpers for the collectors. |
| `stdlib.go` | The JDK packages and the `java.lang` default imports. |
| `spec.go` | Spec helpers and `SharedTable`, the table Java and Kotlin share. |
| `jvm.go`, `common_prefixes.go` | Package-prefix detection: the declared packages, then their shortest telling prefixes. |

## Go: `internal/analyze/golang`

The package parses with `go/parser` from the standard library, so it pins
no grammar and needs no cgo. `Facts.Private` is the parsed `*source`
(file set, AST, scope, generated flag), set only on a full `Collect`.

- **Collect side:** `source.go` (parse modes, the generated flag, the
  syntax warning), `module.go` (the nearest `go.mod` and the scope),
  `declarations.go` (table declarations), `receiver.go` (member owners).
- **Resolve side:** `resolver.go` (the per-file resolver and its rule
  set), `units.go` (type, fragment, `(outside types)` and file units),
  `walker.go` (the walk with its ancestors), `recorder.go`, `names.go`
  (symbol lookup), `references.go`, `imports.go`, `import_name.go`,
  `import_doubts.go`, and one file per rule: `branches.go`,
  `error_check.go` and `error_name.go` (the shape, and proof that its
  name is an error), `loops.go`, `logical.go`, `function_arguments.go`,
  `method_values.go`, `coupling.go`, `variables.go`, `embedding.go` and
  `defer_recover.go` (the last two only report sightings).

## What is shared and what is not

Grammar-agnostic tree-sitter mechanics live in
`internal/analyze/internal/treesitter`: the parse budget, the cursor walk
with its frame per ancestor, child accessors, source ranges, syntax-error reporting and the occurrence
sort. Go uses only its syntax-error wording. Everything in
[tree-sitter-grammars.md](tree-sitter-grammars.md) applies to a
tree-sitter analyzer alone; Java and Kotlin have a
`TestGrammarResolvesEveryKind` test in `grammar_test.go`.

The node-kind table, the item rules, the unit rules and the import walk
stay in each language package. When you add a language, copy the shape of
the two steps, not the file list of another language.

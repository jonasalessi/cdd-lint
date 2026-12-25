# Editor integration

This page is the contract that the IntelliJ and VS Code plugins parse. A
change to a field on this page is a change to the contract.

**Version 2 of the contract is breaking.** It comes with configuration
schema v2. These parts of version 1 are removed: the `metric` and `score`
fields of an occurrence, the `unit` field of an occurrence, float totals
and the metric ids (`code_branch`, `condition`, `lambda`,
`internal_coupling`, `external_coupling`). A plugin that reads version 1
must be updated before it uses a `cdd` of this release.

## How a plugin runs `cdd`

```sh
cdd check --all --explain --format json
```

To check again only the files that were saved, give their paths:

```sh
cdd check src/order/service.ts,src/order/repository.ts --all --explain --format json
```

`--all` selects which units are listed. `--explain` adds the occurrences of
each listed unit. A plugin uses both, so that a unit under its limit still
shows where its points come from.

A run with paths is a **narrowed run**. It reads the declarations of every
other file of the project, and it reports every unit that has code in the
named files. Each of these units is counted whole, with its members in
other files. So a narrowed run gives the same result for a unit as a full
run.

## The JSON report

The source of the schema is `internal/report/schema.go`. The golden file
`internal/report/testdata/golden/report-explain.json` shows a full example.

```json
{
  "root": "/projects/shop",
  "blocked": true,
  "filter": "all",
  "explain": true,
  "partial": false,
  "elapsed_ms": 1234,
  "files": [
    {
      "path": "src/checkout.ts",
      "language": "typescript",
      "units": [
        {
          "name": "CheckoutService",
          "kind": "class",
          "files": ["src/checkout.ts", "src/checkout.extra.ts"],
          "line": 12, "col": 1,
          "side": "production",
          "limit": 7,
          "total": 9,
          "status": "violation",
          "items": [
            {"id": "conditional_branch", "count": 4, "points": 1, "subtotal": 4},
            {"id": "optional_chaining", "count": 3, "points": 0, "subtotal": 0}
          ],
          "occurrences": [
            {"item": "conditional_branch", "path": "src/checkout.ts",
             "line": 14, "col": 5, "end_line": 14, "end_col": 9,
             "count": 1, "points": 1}
          ]
        }
      ],
      "warnings": ["unsupported syntax at 42:7, unit skipped"]
    }
  ],
  "uncovered": [
    {"language": "typescript", "construct": "decorator", "count": 2,
     "example": {"path": "src/checkout.ts", "line": 11}, "reason": "not_covered"},
    {"language": "typescript", "construct": "function_argument", "count": 1,
     "example": {"path": "src/money.ts", "line": 4}, "reason": "doubt",
     "question": "Is this argument a function? cdd sees a sign of one but no proof."}
  ],
  "summary": {"units": 4, "violations": 1, "at_limit": 1}
}
```

### Run fields

| Field | Meaning |
| --- | --- |
| `root` | The directory that every path is relative to. |
| `blocked` | `true` when a violation fails the run under the configured enforcement. A unit at its limit never sets it. |
| `filter` | `violations` without `--all`: the listed units have the status `violation` or `at_limit`. `all` with `--all`: every unit is listed. |
| `explain` | `true` with `--explain`. |
| `partial` | `true` when the timeout stopped the run. The report covers the files analyzed before the timeout and, when it elapsed during parsing, the parsed files resolved in the tenth of the timeout that follows. |
| `elapsed_ms` | The time of the run, in milliseconds. |
| `files` | The declaration files of the listed units, in path order, and the files with warnings. |
| `uncovered` | Always present, `[]` when empty. It counts the whole run, not only the listed units. |
| `warnings` | Run warnings, for example an enforcement that is not active or a nested `cdd.config.yaml` that the run ignores. Absent when empty. |
| `summary` | `units`, `violations` and `at_limit` of the whole run, whatever the filter. |

### File fields

| Field | Meaning |
| --- | --- |
| `path` | The file, relative to `root`. |
| `language` | The language id: `go`, `java`, `kotlin` or `typescript`. |
| `units` | The listed units **declared** in this file. A unit with members in other files is listed only once, under its declaration file. |
| `warnings` | What the analyzer could not read in this file, for example a syntax error. A file with a syntax error has no units. Absent when empty. |

### Unit fields

| Field | Meaning |
| --- | --- |
| `name` | In `type` mode, the type name, qualified as `Scope.Name` when two units share a name. For code outside types, `<path> (outside types)`. In `file` mode, the path. |
| `kind` | The declaration kind (for example `class`, `interface`, `enum`, `struct`), or `outside_types`, or `file`. In Go, `methods` is a unit of the methods of a type that no measured file declares, such as one in a generated file. |
| `files` | The files of the unit. The declaration file is first. |
| `line`, `col` | The declaration of a type unit. The first line of code outside types for an `outside_types` unit. `1`, `1` for a `file` unit. |
| `side` | `production` or `test`. |
| `limit` | The limit that applies: `icp-limits` for production, `test-icp-limits` for tests when it is set, else `icp-limits`. |
| `total` | The ICP of the unit, an integer. |
| `status` | `violation` when `total` > `limit`. `at_limit` when `total` = `limit`. `ok` when `total` < `limit`. |
| `items` | The breakdown, in the canonical item order. It has every configured item that applies to the side of the unit, also with count 0. `subtotal` = `count` × `points`. |
| `occurrences` | Only with `--explain`; absent without it. An empty list when the unit counted nothing. |

### Occurrence fields

| Field | Meaning |
| --- | --- |
| `item` | The item id. |
| `path` | The file of the occurrence. A unit can have occurrences in several files. |
| `line`, `col`, `end_line`, `end_col` | The span, 1-based. The end points just after the construct, as an editor selects text. |
| `count` | How many occurrences the span holds, usually 1. |
| `points` | `count` × the points of the item: what the span adds to `total`. |

For `contextual_coupling`, the span is the first reference to each type in
the unit. The analyzer never invents a position: a construct without a
position has no occurrence.

### Uncovered fields

| Field | Meaning |
| --- | --- |
| `language` | The language id. |
| `construct` | The construct id, for example `decorator`, `optional_chain`, `implements`, `unresolved_import`. |
| `count` | The occurrences in the whole run. |
| `example` | `path` and `line` of the first occurrence. |
| `reason` | `not_covered`: no configured item covers the construct. `doubt`: the analyzer could not classify it, so it counts only as what it surely is, often nothing; a Go `if` that may be an error check counts as a `conditional_branch`. |
| `question` | The question for the team. Only for a doubt, and absent when empty. |

## The XML report

`--format xml` carries the same fields as the JSON report, as attributes.
The lists are elements: `<files><file>`, `<units><unit>`, `<items><item>`,
`<occurrences><occurrence>`, and `<uncovered><construct>` with an
`<example>` child. The golden file is
`internal/report/testdata/golden/report-explain.xml`.

## The error document

A run that fails before it has a report writes the error to stdout instead,
in the format that `--format` names:

```json
{
  "error": {
    "code": "E1001",
    "title": "Configuration file not found",
    "message": "cdd.config.yaml",
    "hint": "Run `cdd init` to create one, or pass `--config \u003cpath\u003e`.",
    "docs_url": "https://github.com/jonasalessi/cdd-lint/blob/main/docs/errors.md#e1001"
  }
}
```

| Field | Meaning |
| --- | --- |
| `code` | The entry in the [error reference](errors.md). It never changes meaning, so match this and not the texts. |
| `title`, `hint`, `docs_url` | What happened, the next step and the section of the reference. |
| `message` | Why, with the actual values and paths. |

Only `message` is always present. The other fields are absent for a failure
that is not in the reference. `--format xml` writes `<error code="...">` with
the other fields as elements.

Read `error` before the fields of a report. There is no error document when:

- the run has a report, also a partial one after a timeout;
- the format is `console`, or comes from `reporter.format` and not from the
  flag;
- the value of `--format` is unknown;
- an unknown flag comes before the command, as in
  `cdd --nope check --format json`.

Every failure is also on stderr, in every format, as text that starts with
`cdd: `. Further lines of a message start with `  | ` there; `message` in the
document has them without that mark.

## The console report

The console format is plain key-value text with no color. A coding agent
or a script can split each line on spaces and on `=`.

The first line is the headline:

```
cdd check: PASS|WARN|FAIL violations=N at_limit=N units=N blocked=B root=R elapsed=E[ partial=true]
```

`PASS` means no violations. `WARN` means violations that do not block.
`FAIL` means violations that block. Each unit is one record:

```
<status>: <path>:<line>:<col> <kind> <name> icp=<total> limit=<limit>[ over=<n>] side=<side>
  files: <path> <path> ...
  items: <id>=<count>x<points>=<subtotal> ...
  icp: <path>:<line>:<col>-<end_line>:<end_col> <item> +<points>
```

- `<name>` can hold spaces (`pkg/a.go (outside types)`): it runs from
  the space after `<kind>` to the last ` icp=` of the line.
- `files:` is present only when the unit has more than one file.
- `items:` lists only the items that occurred, or `none`.
- `icp:` lines are present only with `--explain`, one per occurrence.

The records come in this order: violations, then units at their limit,
both worst first (by `total` − `limit`, then by `total`, path and line),
then the `ok` units. After the records come the uncovered lines:

```
not_covered: <language> <construct> count=<n> example=<path>:<line>
doubt: <language> <construct> count=<n> example=<path>:<line> question="<question>"
```

The Markdown format shows the same order: violations, at-limit units, other
units, then the uncovered list.

## Exit codes

The exit codes did not change in version 2. A unit at its limit never fails
a run. See the [CLI reference](cli.md#exit-codes).

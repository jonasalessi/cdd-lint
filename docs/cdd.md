# Cognitive-Driven Development (CDD)

Cognitive-Driven Development (CDD) is a design technique that limits the
complexity of each code unit. It is based on Cognitive Load Theory: the
working memory of a reader holds only a small number of items at one time.
Each construct that a reader must track while reading a unit uses part of
that memory. CDD gives each construct a cost in Intrinsic Complexity Points
(ICPs), and it sets a limit for each unit. A unit above the limit must be
split before it merges.

The method comes from the ICSME 2020 paper:

> Tavares de Souza, A. L. O., Costa Pinto, V. H. S. 2020.
> Toward a Definition of Cognitive-Driven Development. 2020 IEEE
> International Conference on Software Maintenance and Evolution (ICSME),
> pp. 776-778. https://doi.org/10.1109/ICSME46990.2020.00087

[Feature 12](features/12-counting-model-v2/task.md) records the
decisions behind the current counting model: units, items, the templates
per language and the report.

## 1. Items and the limit

CDD has two parts:

1. **Items.** The team agrees which constructs add to the cognitive load of
   a reader. Each construct is one item, with a cost in whole points per
   occurrence. An item at 0 points is counted and shown, but adds nothing.
2. **A limit.** The team agrees on the maximum ICP of one unit.

A unit above the limit has the same status as code that does not compile:
the team refactors it before review. A unit with an ICP equal to the limit
is "at limit". It passes, but one more branch makes it fail.

The method does not fix one list of items: the team selects them. One item
is enough. `cdd` groups the constructs in families. Its base set of items,
aligned with Table I of the paper, has five items. The other families are
in the templates per language.

| Construct | Cost | `cdd` item | In the base set |
| --- | --- | --- | --- |
| Each branch of a conditional: `if`, `else if`, `else` | 1 each, so if-else is 2 | `conditional_branch` | yes |
| Each branch of a multiple selection: `case`, `default` | 1 each | `switch_case` | yes |
| `try`, each `catch`, `finally` | 1 each, so try-catch-finally is 3 | `exception_handling` | yes |
| A type of the project that the unit names | 1 per distinct type | `contextual_coupling` | yes |
| A function passed as an argument | 1 each | `function_argument` | yes |
| Ternary operator | 1 each | `conditional_expression` | no |
| Loops: `for`, `while`, `do-while` | 1 each | `loop`, and `nested_loop` for a loop inside a loop | no |
| Logical operators `&&`, `\|\|` (and TypeScript `&&=`, `\|\|=`) | 1 each | `logical_operator` | no |
| `extends` of a class | 1 each | `inheritance` | no |
| Infrastructure, framework and library code | 0 | no item: what is not an item costs nothing | |

The templates add `optional_chaining` (`?.`, `??`, Kotlin `?:`) and, for
Go, `error_check`. The [CLI reference](cli.md#the-item-vocabulary) lists
every item with its default per language.

## 2. Units and counting rules

### Units

A **unit** is the code that one limit applies to. Each language has a unit
setting: `type` or `file`.

**`type`.** Each top-level type is one unit, with all its members. A
top-level type is a class, interface, enum, record, annotation, object,
type alias, struct or named type.

- Members in other files belong to the same unit. Example: Go methods with
  a receiver, in another file of the same package.
- A type declared in more than one file of the same package and language,
  such as a Go type with one declaration per platform behind build tags,
  is one unit. The declaration file that comes first in path order owns
  it, and the other declarations join it like members.
- Nested, anonymous and local types are not units. Their code counts in the
  top-level type that contains them.
- All code outside types in one file is one more unit, named
  `<file> (outside types)`. This code is free functions, top-level
  statements, and module-level constants and variables, typed or not. A
  type declared inside a free function counts in this unit. A file without
  code outside types has no such unit.

**`file`.** Each source file is one unit, named by its path.

When two units have the same name, the report qualifies each name with its
package or module.

**Production or test.** A unit is a test unit when the file that declares
it matches the `tests` globs. All other units are production units. A unit
never mixes the two sides. A member in a file of the other side counts in
the `(outside types)` unit of its own file, and its type is then coupling
like any other type. An excluded file is never measured: a member in it is
not part of any unit, but its types are still project types.

Test units have their own limit, `test-icp-limits`. Without it, the
production limit applies to tests.

### How to count

1. **Each item is counted independently.** A construct that two items
   describe counts in both. Example: `extends` of another unit counts in
   `inheritance` and in `contextual_coupling`. When an item excludes a
   construct, the code inside that construct still counts.
2. **The rule of the item decides.** Each item has a fixed rule per
   language. [languages.md](languages.md) gives each rule, with what it
   counts and what it does not count.
3. **Count what is written, not the intent.**
   `if err != nil` is an `if`. It is an error check only when the
   `error_check` item is configured and the code has the exact shape that
   the item names.
4. **All code of the unit counts**, nested functions, lambdas and closures
   included. Comments, string literals and import lines do not count. The
   code inside a template-literal substitution counts.
5. **Items at 0 points are counted** and show in the breakdown.
6. **When in doubt, do not count.** When the
   analyzer cannot prove that a construct matches an item, it does not
   count it. It reports a doubt with a question for the team. Examples:
   a name passed as an argument that may or may not be a function, or a
   loop in a lambda enclosed by another loop.

Declarations do not count by themselves. Functions, methods,
constructors, fields and imports add points only when an item describes
them.

### Contextual coupling

`contextual_coupling` counts 1 for each **distinct** type of the project
that the unit names, in any position. A type that the unit names ten times
counts once. These rules apply:

- A reference to a static member or an enum constant (`Plan.Gold`) names
  the type.
- A local, a parameter or a field with the same name as a type is not a
  reference to the type.
- An inferred type that is never named does not count.
- The unit does not count itself or its nested types. In `file` mode, a
  type declared in the same file is part of the unit.
- Project functions, constants and modules are not coupling.
- Types of the language, the standard library, frameworks and third-party
  packages are not project types. Neither is code copied into the
  repository from a dependency under a `vendor` or `third_party`
  directory, which a run never enters. A type in a file that `exclude`
  matches is still a project type: `exclude` decides what is measured, not
  what the project declares.

ICP is a measure inside one unit. It never adds the ICP of the units that a
unit uses.

### Uncovered constructs

A construct is **covered** when the rule of a configured item names it, to
count it or to exclude it, on either side. The report lists each construct
that appears in the code and that no configured item covers, with its count
and one example. It also lists each doubt with its question. This list is
what the team has not decided yet. It counts every unit, units under the
limit included, and it never changes the ICP.

## 3. The workflow

1. **Agree on the items** and their points. `cdd init` writes the
   template of each language as the start.
2. **Agree on the limit.** See section 4.
3. **Write the feature.** Make it work and test it first.
4. **Measure.** `cdd check` computes the ICP of each unit.
5. **Compare with the limit.** A unit above the limit is a violation. A
   unit equal to the limit is at limit.
6. **Refactor each violation.** Move code to another unit: extract a
   collaborator, move a check into the object that owns the state, or
   replace a chain of type checks with polymorphism. A move to another
   function of the same unit does not change the ICP. Measure again.
7. **Review.** CI runs `cdd check`. In retrospectives, the team decides on
   the uncovered constructs and calibrates the items and the limit.

## 4. The limit

The paper suggests 7 for web applications with a team of mixed experience,
and 10 to 12 for frameworks and libraries. The `cdd init` templates use 7
for production code and 10 for tests.

### A. Greenfield and legacy

| | Greenfield | Legacy |
| --- | --- | --- |
| Default limit | 7 | 25 |
| Recommended band | 7 to 14 | 20 to 40 |
| Test limit written by `cdd init` | 10 (from the template) | none: the production limit applies |
| Existing code | Must obey the limit from the first commit. | Measure it first. Do not force refactoring of stable code. |
| New code | Must obey the limit before review. | Must obey the limit before review. |
| Over time | CI blocks every violation. | Make the limit lower as the team learns. |

A limit outside the band is a warning, not an error.

### B. Limits per layer

One configuration can set a different limit for each path pattern. Some
teams use these values:

- **Adapters** (controllers, request handlers): 7 to 10. They receive,
  parse, validate and delegate. They have few business branches.
- **Use cases** (application layer): 14 to 20. They coordinate domain
  objects and infrastructure.
- **Domain entities**: a value between the two. Their logic stays near
  their own state.

## 5. Known exceptions

1. **Contract classes (DTOs, serializers).** An external schema can make
   them large, and a split changes the wire format. Give their paths a
   higher limit, up to 20.
2. **Core algorithms.** Some domain engines stay above the limit after
   careful decomposition. A split of the type across files does not help:
   the members in other files belong to the same unit. Give the path its
   own limit and write down the reason in the review.

## 6. Observed effects

Teams that use CDD report these effects:

- Classes stay small, at about 59 lines on average, and methods stay under
  24 lines, under 7 on average.
- A limit stops a class from collecting secondary responsibilities, so god
  classes do not grow.
- Units with fewer paths and fewer couplings need smaller tests.

## Design decisions

- **One configuration per run.** `cdd` uses one `cdd.config.yaml` per run,
  with per-path patterns. A root run warns about each nested
  `cdd.config.yaml` and ignores it.
- **A fixed vocabulary.** Items have fixed ids and fixed rules per
  language, in place of free-text descriptions.
- **Kotlin** starts from the Java defaults, with the test globs and the
  test limit of Java. Kotlin has no ternary, so `conditional_expression`
  is not there; `optional_chaining` (`?.` and `?:`) is at 0 points.
- **Optional extra items.** `framework_coupling`, `stdlib_coupling` and
  `local_variable` are off by default.
- **Excluded files stay in the project.** `exclude` and `include` decide
  which files are measured. A file they leave out is still read for its
  declarations, in every run, so a narrowed run and CI see the same
  project types.
- **No hotspots or extraction suggestions.** With `--explain`, the report
  gives each occurrence, but it does not suggest a refactoring.

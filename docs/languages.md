# Language support

`cdd` has an analyzer for each language that `init` can configure:
TypeScript, Java, Kotlin and Go. All four use the same
[item vocabulary](cli.md#the-item-vocabulary), so a mixed project
reads as one report. This page gives, for each language, what each item
counts, what it does not count, how units and coupling are found, which
doubts the analyzer reports, and what it cannot see.

## Rules for all languages

- **The whole project.** A run reads the declarations of every file of a
  configured language. It then counts the files in scope with this project
  table. So same-package types without an import are coupling, Go methods
  join their type across files, and an imported function is not taken for
  a type. A file that `exclude` matches or `include` leaves out is still
  part of the project: its types are project types, but it is never
  measured, its members belong to no unit, and it adds no doubt and no
  warning.
- **Directories a run never enters.** `.git`, `node_modules`, `vendor` and
  `third_party` are never entered. `build`, `target`, `out` and `dist` are
  build output, never entered, when their parent directory holds a build
  manifest: `pom.xml`, `build.gradle`, `build.gradle.kts`,
  `settings.gradle`, `settings.gradle.kts`, `build.xml` or `package.json`.
  Elsewhere they are packages like any other, such as a Go package
  `internal/build`. The files of a directory a run never enters are not
  part of the project. A path named on the command line is entered.
- **What counts.** All code of the unit counts, nested functions, lambdas
  and closures included. Comments, string literals and import lines never
  count.
- **Each item on its own.** A construct that two items describe counts in
  both. The analyzer counts every item that the language supports; the
  configuration then selects the items and their points.
- **No type checking.** The analyzers read the syntax and the project
  table. When a construct needs types to classify, it is a doubt: it is
  reported with a question and never counted.
- **Syntax errors.** A file that does not parse gets a `syntax error`
  warning and has no units.
- **Same-file types in `file` mode** are part of the unit, so they are not
  coupling. In `type` mode, another type of the same file is coupling.
- **Uncovered constructs.** Each analyzer reports a sighting of each
  construct of the family table that it sees, counted or not. The
  report lists the sightings that no configured item covers. Each section
  below lists the constructs that the language reports.

## TypeScript

The analyzer reads `.ts`, `.tsx`, `.mts` and `.cts` files. The template
unit is `file`.

### Units

- **`type`**: each top-level class or abstract class (kind `class`),
  `interface`, `enum` and type alias (kind `type`) is a unit. `export` and
  `declare` do not change this. Declarations with the same name merge into
  one unit.
- **`(outside types)`**: every other statement with code: functions,
  module-level constants and variables, top-level `if` and other
  statements, namespaces, `declare module` and an anonymous
  `export default class {}`. Its position is the first such statement.
- Import lines, re-exports, export lists and `export default Name` are not
  code.
- A class declared inside a function counts in the unit of that function.
- **`file`**: one unit per file, kind `file`, at 1:1.

### Items

| Item | Counts 1 per occurrence | Does not count |
| --- | --- | --- |
| `conditional_branch` | Each `if`, each `else if` (on its `if`) and the final `else`. | The ternary; `switch`. |
| `switch_case` | Each `case` and each `default`. `case "a": case "b": ... case "c": ... default:` is 4. | |
| `conditional_expression` | Each ternary, inside JSX and inside a template substitution too. | Conditional types. |
| `loop` | `for`, `for...of`, `for...in`, `for await`, `while`, `do...while`, nested loops included. | `map`, `filter`, `forEach` and other iteration calls. |
| `nested_loop` | One more for each loop inside another loop. | A loop in an arrow function, function expression, generator, function or method inside the loop: it is a doubt. |
| `logical_operator` | Each `&&` and each `\|\|` token. `a && b` is 1, `a && b && c` is 2. | `!`; bitwise operators; `??`; `?.`. `&&=` and `\|\|=` are doubts. |
| `optional_chaining` | Each `?.` token (member, index or call), each `??` and each `??=`. `a?.b?.c` is 2. | |
| `exception_handling` | The `try`, each `catch` and the `finally`. | `throw`; a Promise `.catch()`. |
| `contextual_coupling` | Each distinct project class, interface, type alias or enum that the unit names outside import lines. | Project functions, constants and namespaces; library types. |
| `function_argument` | Each function passed as an argument to a call or to `new` (see below). | A JSX prop; a lambda that is not an argument (`const f = () => 1`); a call result; a spread. |
| `inheritance` | Each `extends` of a project class, imported or from the same file, also through `ns.Base`. | `implements`; `extends` between interfaces; a package or built-in class (`EventEmitter`); a mixin call; a parent that does not resolve. |
| `framework_coupling` | Each distinct name that the unit uses from a third-party package. | |
| `stdlib_coupling` | Each distinct name that the unit uses from a Node.js built-in module. | |
| `local_variable` | Each variable declarator (a destructuring is 1), each class field, each `for...of` and `for...in` binding declared with `let`, `const` or `var`. | Parameters; `catch` parameters. |

`implements` and `extends` between interfaces still name a type, so they
count in `contextual_coupling`. `extends` of another unit counts in
`inheritance` and in `contextual_coupling`.

### Function arguments

A function literal passed as an argument always counts: an arrow function,
a function expression or a generator. This includes the callbacks of
`then`, `catch` and hooks.

A name passed as an argument counts only when it provably holds a
function: a function declaration, a `const` initialized with an arrow
function or a function expression, or an imported project function. So
`xs.map(helper)` with an imported project function `helper` is 1
`function_argument` and 0 coupling.

A name is a doubt in these cases:

- it is annotated with a function type, with `Function`, or with a type
  alias of a function type (a parameter `cb: () => void`, for example);
- it gives no proof either way (no annotation, `any`, `unknown`, a call
  initializer, a global, an external import or a member such as `o.run`)
  and it is an argument of a known callback method: `map`, `filter`,
  `find`, `findIndex`, `some`, `every`, `reduce`, `reduceRight`, `flatMap`,
  `forEach`, `sort`, `then`, `catch`, `finally`, `addEventListener`,
  `setTimeout`, `setInterval`.

Any other name adds nothing. The method lists match the method name only,
whatever the receiver.

### Coupling

A name counts when it resolves to a class, interface, type alias or enum
of the project. The analyzer resolves an import specifier in this order:

1. a relative path (`/` is the project root);
2. the first matching `paths` pattern, longest prefix first (see
   [tsconfig files](#tsconfig-files));
3. a configured prefix of `internal_coupling.packages`, from the root and
   then from `src/`;
4. `baseUrl`, only when a file is found there;
5. a Node.js built-in module: a `node:` specifier, or a first path segment
   that is a built-in name, so `fs` and `fs/promises` are built-ins and
   `node-fetch` is not;
6. else a third-party package.

For a project path, the analyzer tries the exact path; for a `.js`,
`.jsx`, `.mjs` or `.cjs` specifier, the TypeScript file and then the
declaration file of that name (`a.js` is `a.ts`, then `a.d.ts`); the path
with each TypeScript extension, then with `.d.ts`, `.d.mts` and `.d.cts`;
then `index.ts`, `index.tsx` and `index.d.ts`. It follows re-exports:
`export *`, `export * as ns`, `export { a as b } from`, exported imports
and `export default Name`, also when `Name` is imported. A project module
of an `export *` wins over a package, whatever their order. `import type`
is a normal import.

- A member of a namespace import (`m.Order`, `import x = require()`), or
  of a name that a barrel re-exports with `export * as m`, names `Order`.
- A module that declares a type and a value with the same name, such as
  an interface and a namespace, exports the type under that name.
- An enum member (`Plan.Gold`) names the enum.
- A local, parameter or class member declared in an enclosing scope hides
  a value with the same name, also when it is declared after the mention.
  A type parameter hides a type. A parameter named `Order` does not hide
  the type `Order`.
- The unit does not count itself.

### tsconfig files

The analyzer reads `baseUrl` and `paths` from the root `tsconfig.json`.

- A relative `extends` (`./`, `../`, with or without `.json`, or a list
  of them) is followed. The file inherits `baseUrl` and `paths`, its own
  settings win, and a later file of the list wins over an earlier one.
- Each setting is relative to the file that sets it: `baseUrl` to its
  directory, and `paths` targets to `baseUrl` when one is set, else to the
  directory of the file that sets `paths`.
- When the root `tsconfig.json` has `references`, as solution-style
  projects such as Vite and Angular do, the `paths` of each referenced
  configuration (`tsconfig.app.json`, or a directory's `tsconfig.json`)
  are read too, with its own `extends` and `baseUrl`. So `@/x` resolves
  into the project and is not a package.
- The `paths` keys are also the internal prefixes that `auto_detect`
  finds.

### Uncovered constructs and doubts

The analyzer reports these constructs: `if`, `else_if`, `else`, `case`,
`default`, `ternary`, `loop`, `nested_loop`, `higher_order_iteration`,
`try`, `catch`, `finally`, `throw`, `promise_catch`, `logical_operator`,
`nullish`, `optional_chain`, `function_argument`, `function_prop`,
`decorator`, `anonymous_class`, `extends_class`, `implements`,
`interface_extends`, `project_type` and `project_function`. No item covers
`decorator`, so a decorator is always `not_covered`. `loop` covers
`nested_loop`, so a nested loop is not listed when only `loop` is
configured, and `function_argument` covers `promise_catch`, since its
rule names the `then` and `catch` callbacks.

| Doubt construct | Question |
| --- | --- |
| `logical_assignment` | Is &&= or \|\|= a logical operator? No item says, so it is not counted. |
| `function_argument` | Is this argument a function? cdd sees a sign of one but no proof. |
| `unresolved_import` | Which project file does this import name? cdd cannot resolve it. |
| `nested_loop` | Is this loop nested? A loop encloses the function it runs in. |

None of these constructs counts. Each doubt is listed only when the item
it would count as is configured for the file and adds points there:
`logical_operator` for `&&=` and `||=`, `function_argument` for an
argument, `contextual_coupling` for an import, and `nested_loop` for a
loop in a function that a loop encloses.

An internal import of an asset (`.css`, `.svg`, `.json`, `.md` and
similar) that resolves to no file is not a doubt.

### Known limitations

- No type checker: a name is judged by its initializer and its annotation
  only. An unannotated name passed to a known callback method is a doubt.
- An imported constant loses its annotation, so an imported
  `const h: Handler` gives no proof.
- A package `extends` (`@tsconfig/node20/tsconfig.json`) is not followed,
  and a referenced configuration adds only its `paths`.
- The root `tsconfig.json` leads to at most 256 configuration files
  through `extends` and `references`, of at most 16 MiB together, and
  keeps at most 10,000 `paths` entries from them. A file past the file or
  byte bound adds nothing, and one whose `paths` exceed the entries left
  adds no `paths`. Once the files or the bytes are spent, the remaining
  `extends` and `references` add nothing, even a file read before. A file
  that several names lead to, symlinks included, counts once. An `extends`
  that leads back to a file of its own chain adds nothing either.
- Resolving one file follows re-exports through at most 100,000 exported
  names. A name past the cap is unresolved: it adds no coupling, and its
  import is an `unresolved_import` doubt.
- The parent of a mixin call is not resolved.
- The Deno and Bun standard libraries are not recognised: a URL import or
  a `bun:` import is third-party.
- Browser globals such as `document` and `fetch` are never imported, so
  they add no coupling.
- `**/*.d.ts`, `**/*.d.mts` and `**/*.d.cts` are excluded by default. An
  excluded declaration file is still read for its declarations, so a type
  that only a declaration file declares is a project type.
- The body of `declare module "m"` and of `declare global` declares
  nothing, so a type declared there is not a project type. A type that a
  script `.d.ts` declares globally is never imported, so it adds no
  coupling.
- A namespace is a project value: a member of it (`API.User`) is not
  resolved.
- The pinned `tree-sitter-typescript` grammar rejects a line break after
  `export` (such as `export` followed by `default` on the next line). The
  analyzer reparses a space-bridged copy of the file and restores the
  original positions when it parses cleanly.

## Java

The analyzer reads `.java` files. The template unit is `type`.

### Units

- **`type`**: each top-level `class`, `interface`, `enum`, `record` and
  `annotation` (`@interface`) is a unit, at the keyword after its
  modifiers and annotations. Nested, local and anonymous types count in
  the top-level type that contains them. There is no visibility filter.
- **`(outside types)`**: the top-level methods, fields and statements of
  a compact source file. A top-level class beside them is its own unit.
- **`file`**: one unit per file, kind `file`, at 1:1.

### Items

| Item | Counts 1 per occurrence | Does not count |
| --- | --- | --- |
| `conditional_branch` | Each `if`, each `else if` and the final `else` (on the `else` keyword). | The ternary; `switch`. |
| `switch_case` | Each `case` label and each `default`, in statements and in switch expressions. `case A: case B:` is 2, `case A, B ->` is 1, `case null, default` is 1. | A guard `case X x when c` adds nothing (it is a `case_guard` sighting). |
| `conditional_expression` | Each ternary. | |
| `loop` | `for`, for-each, `while`, `do`, nested loops included. | Stream and collection calls. |
| `nested_loop` | One more for each loop that has an enclosing loop. A loop three levels deep adds 1 for itself. | A loop across a method, constructor, class body (anonymous and local classes too) or static initializer. A loop in a lambda that a loop encloses is a doubt. |
| `logical_operator` | Each `&&` and each `\|\|`. | `!`; `&`, `\|`, `^`. |
| `exception_handling` | The `try` (with resources too), each `catch` (a multi-catch `A \| B` is 1), the `finally`. | `throw`; `throws`. |
| `contextual_coupling` | Each distinct project type that the unit names: in a type position, as the object of a call, as the head of a field access (`Plan.GOLD`), as a method-reference qualifier, or as an annotation. | Project methods through a static import; JDK, framework and library types. |
| `function_argument` | Each lambda, method reference or anonymous class (`new X() { ... }`) written in an argument list, inside parentheses or a cast too. `xs.forEach(System.out::println)` is 1, and so is `run((Runnable) () -> {})`. | A lambda stored in a variable; a returned anonymous class. |
| `inheritance` | Each `extends` of a class that resolves to a project type, also on nested and local classes of the unit. | `extends` of a JDK or framework class (`extends Thread`); `implements`; `extends` between interfaces; an anonymous class. |
| `framework_coupling` | Each distinct framework or third-party type named, annotations included (`@Service`). | |
| `stdlib_coupling` | Each distinct JDK type named, annotations included (`@Override`). | |
| `local_variable` | Each declarator of a local, a field or an interface constant (`int a, b;` is 2), a `for` init local, a named `try` resource, the for-each binding, each record component. | Parameters; `catch` and lambda parameters; pattern bindings; enum constants. |

### Coupling

Java and Kotlin share one project table, so a Java class names a Kotlin
type of the same package, or imports one, as it would a Java type, and the
other way around. A run on one Java file reads the declarations of the
Kotlin files too.

A simple name resolves in the order of the compiler:

1. a variable, parameter, field, `catch`, lambda or pattern binding of the
   unit with the same name, in an expression or call position, hides the
   type: nothing counts;
2. the unit itself, its nested and local types, and its type parameters:
   nothing counts;
3. a single-type import;
4. a type of the same package;
5. an on-demand import of a project package (`import com.acme.*`) or of
   the nested types of a project type (`import com.acme.Outer.*`);
6. the default `java.lang` types.

The project table records the nested types of each type under its
top-level type, and whether each type is a class, an interface, an enum,
a record or an annotation. A nested type couples to its top-level type. A
static import names a type only when the table records it as a nested
type (`import static com.acme.Outer.Inner`). Any other static import of a
project type brings in a member, which adds no coupling.

A fully qualified name written inline (`com.acme.money.Money`) counts when
it names a project type. The analyzer classifies an import outside the
project as standard library when it is under `java.`, `jdk.` or a `javax.`
package that the JDK ships (`javax.crypto`, `javax.sql`, `javax.swing`,
`javax.xml` and others). Everything else is third-party, `javax.inject`,
`javax.servlet` and `javax.persistence` included.

### Uncovered constructs and doubts

The analyzer reports these constructs: `if`, `else_if`, `else`, `case`,
`default`, `case_guard`, `ternary`, `loop`, `nested_loop`,
`higher_order_iteration` (a call such as `xs.forEach(h)` whose argument
is not a function literal or reference), `logical_operator`, `try`,
`catch`, `finally`, `throw`, `function_argument`, `extends_class`,
`implements`, `interface_extends`, `anonymous_class`, `project_type` and
`project_function`.

| Doubt construct | Question | Counts as if yes |
| --- | --- | --- |
| `unresolved_import` | this import looks internal, but no project declaration matches it (is the file excluded or outside the scanned tree?); is it a project type? | `contextual_coupling` |
| `nested_loop` | a loop encloses the lambda this loop runs in; is it a nested loop? | `nested_loop` |

A doubt counts as nothing. It is listed only when the item it would count
as is configured for the file and the answer could change the ICP.

An import is internal when its path starts with a prefix of
`internal_coupling.packages`, or when its parent package is in the project.

### Known limitations

- No type checking: names match by text. A local with the name of a type
  hides that type in the whole unit, not only in its own scope.
- A simple name that does not resolve, and a type from an on-demand
  import of a package outside the project, add nothing and raise no
  doubt.
- An inline qualified name outside the project counts only for a
  standard-library type in a type position (`java.util.List<String>`).
- A qualified type name or a chain of member accesses of more than 64
  segments (`Plan.GOLD.label` has three) adds no coupling.

## Kotlin

The analyzer reads `.kt` files. Scripts (`.kts`) are not read. `cdd init`
writes the Java defaults for Kotlin (`conditional_branch`, `switch_case`,
`loop`, `nested_loop`, `exception_handling`, `logical_operator`,
`contextual_coupling`, `function_argument` and `inheritance` at 1 point),
plus `optional_chaining` at 0 points, with the test globs and the test
limit of Java. The template unit is `type`.

### Units

- **`type`**: each top-level `class` (data, sealed and annotation classes
  too), `interface` (`fun interface` too), `enum` (`enum class`),
  `object` and `typealias` is a unit. A `typealias` couples to the types
  that it names. Nested classes, objects and companion objects count in
  the outer type.
- **`(outside types)`**: top-level functions, extension functions and
  top-level properties, at the keyword of the first one. The receiver of
  an extension function names a type, so it counts as coupling.
- **`file`**: one unit per file, kind `file`, at 1:1.

### Items

| Item | Counts 1 per occurrence | Does not count |
| --- | --- | --- |
| `conditional_branch` | Each `if` (as an expression too), each `else if` and the final `else`. `if (a) 1 else 2` is 2. | `when`. |
| `switch_case` | Each `when` arm, with or without a subject, whatever number of values it lists, and the `else` arm. | |
| `loop` | `for`, `while`, `do-while`, nested loops included. | `map`, `filter`, `forEach`, `repeat` and other iteration calls. |
| `nested_loop` | One more for each loop that has an enclosing loop. | A loop across a function, class body, `init`, secondary constructor, getter or setter. A loop in a lambda or anonymous function that a loop encloses is a doubt. |
| `logical_operator` | Each `&&` and each `\|\|`. | `!`; infix `and` and `or`; `?.`; `?:`. |
| `optional_chaining` | Each `?.` and each Elvis `?:`. | `!!`. |
| `exception_handling` | The `try` (as an expression too), each `catch`, the `finally`. | `throw`. |
| `contextual_coupling` | Each distinct project type that the unit names, receivers of extension functions included. | Project functions and properties; library types. |
| `function_argument` | Each lambda, `fun (...)`, `::f` or `Type::f` passed as a value argument (named arguments too), and a trailing lambda (1 per call), after value arguments too (`repeat(3) { }`). | `Foo::class`; a lambda stored in a variable. |
| `inheritance` | Each supertype of a class that resolves to a project class, written with a constructor call (`: Base()`) or without one (`class A : Base { constructor() : super() }`). | A project interface (`: Iface`); delegation `I by d`; supertypes of an `object :` expression; a library class. |
| `framework_coupling` | Each distinct framework or third-party type named, `kotlinx.*` included. | |
| `stdlib_coupling` | Each distinct `kotlin.*` or JDK type named. | |
| `local_variable` | Each property (top-level, member, local, `val (a, b) = p`), each `val` or `var` constructor parameter, each `for` binding (a destructuring is 1). | An interface property without an initializer, delegate or accessor body; plain, `catch` and lambda parameters. |

`conditional_expression` and `error_check` are not supported.

### Coupling

The resolution order is the order of Java, with the Kotlin default
imports in place of `java.lang`: `kotlin.*`, `kotlin.collections`,
`kotlin.ranges`, `kotlin.sequences`, `kotlin.text` and `kotlin.jvm`. They
win over `java.lang`, so `String` is `kotlin.String`. An import alias
binds its alias. A call that resolves to a project top-level function or
property is a `project_function` sighting and never counts.

The table records nested types and kinds as for Java, objects and
companion objects included. An import through a project type names a
type only when its path ends at the type or at one of its recorded
nested types (`import com.acme.Outer.Inner`). An import that goes on to
a member, such as `import com.acme.Rates.rate` or the enum entry
`import com.acme.Plan.GOLD`, adds no coupling to that type, as a Java
static import does. `import com.acme.Outer.*` brings in the nested types
of `Outer`.

### Uncovered constructs and doubts

The analyzer reports the constructs of Java without `case_guard` and
`ternary`, and with `optional_chain` and `elvis`. The template items
cover all of them: `loop`, `logical_operator` and `inheritance` are in
it, and `optional_chaining` covers `?.` and `?:` at 0 points.

The doubts are those of Java.

### Known limitations

- The tree-sitter grammar rejects a class body whose last member ends on
  the line of its closing brace (`class A { val x = 1 }`), and a block
  comment immediately before a declaration, statement or closing brace on
  the same line after a line break (`/** doc */ val x = 1`). The analyzer
  then reads a copy of the file with balanced block comments replaced by
  spaces (preserving line breaks) and `;` in place of the space before
  that brace (up to 1,000 reparse rounds), which keeps every position, and
  uses it only when it parses.
- The grammar also rejects a call to a function named after a soft
  keyword (`open(x)`) and a guard in a `when` arm (`is String if c ->`).
  Such a file gets a `syntax error` warning, at its first error, and no
  units.
- No type checking, as in Java.
- A chain of member accesses of more than 64 segments adds no coupling,
  as in Java.

## Go

The analyzer reads `.go` files with `go/parser` from the standard library,
so it needs no cgo. The template unit is `type`. A generated file, with
the `// Code generated … DO NOT EDIT.` line before `package`, has no units
and no warning; its declarations are part of the project when the file is
at most 16 MiB, while a larger generated regular file is passed over
without reading its declarations. Non-regular files and non-generated
measured files larger than 16 MiB remain errors.

### Units

- **`type`**: each top-level type is a unit, at the name of the type. Its
  kind is `struct`, `interface` or `type`. Every method with a receiver of
  that type joins the unit, also a method in another file of the same
  package. The unit lists all its files, the declaration file first.
- A method in a file of the other side (a test file for a production type,
  for example) does not join the type. It counts in the
  `(outside types)` unit of its own file, and its receiver type counts as
  coupling there. A method in an excluded file is in no unit.
- When the type is not available, for example in a generated file, the
  methods of a file form a unit of kind `methods`.
- **`(outside types)`**: free functions, `init`, and package-level `var`
  and `const`, so a func literal in a package variable is measured. Its
  position is the first such declaration.
- A type declared inside a function counts in the unit of that function.
- **`file`**: one unit per file, kind `file`, at 1:1. A file with only
  imports has no unit.

### Items

| Item | Counts 1 per occurrence | Does not count |
| --- | --- | --- |
| `conditional_branch` | Each `if`, each `else if` and the final `else`. | An `if` that `error_check` counts, when `error_check` is configured. |
| `error_check` | An `if` without `else` (see below). | Any other `if` about an error. |
| `switch_case` | Each `case` and each `default` of a `switch`, a type switch or a `select`. `case A, B:` is 1. | The `switch` keyword. |
| `loop` | Each `for`, in every form, `range` included, nested loops too. | |
| `nested_loop` | One more for each loop inside another loop of the same function. | A loop in a func literal inside a loop, which is a doubt. |
| `logical_operator` | Each `&&` and each `\|\|`. | `!`; `&`, `\|`, `^`, `&^`. |
| `contextual_coupling` | Each distinct type of the module that the unit names, embedding included. | The type of the unit itself (its receivers); functions, constants and variables of the project. |
| `function_argument` | Each func literal; a name of a project function; a parameter, result, `var` or local declared with a func type, named or not, or bound to a func literal; `pkg.Func` of a project package; a method value `x.M` or method expression `T.M` when `x` is declared with, or bound to a literal of, a project type of any package that has the method `M`, or a project interface. | The target of `go` and `defer` (its arguments still count); a field; builtins; functions and method values of the standard library and of third-party packages, such as `unicode.ToUpper` in `strings.Map(unicode.ToUpper, s)`. |
| `framework_coupling` | Each distinct third-party package that the unit names. | |
| `stdlib_coupling` | Each distinct standard-library package that the unit names: `strings.TrimSpace` names `strings`. | |
| `local_variable` | Each name of a `var` or `const` (package level too), each named struct field, each new name of `:=`, each `range` key and value bound with `:=`. | Parameters; results; interface methods; embedded fields; the `v` of `switch v := x.(type)`. |

Go has no `conditional_expression`, `exception_handling`,
`optional_chaining` or `inheritance`.

### Error checks

An `if` is an error check when all of these are true:

- it is not an `else if`, and it has no `else`;
- it has no init statement, or the init statement is a `:=`;
- its condition is only `x != nil` or `nil != x`, where `x` is an error;
- its body is one `return`.

So `if err := f(); err != nil { return err }` is 1 `error_check` and 0
`conditional_branch`. Without types, `x` is an error when it is named
`err` or ends in `Err`, when it is declared with the type `error`, or when
it is the last of two or more names that `:=` binds to one call.

When the declaration of `x` proves that it is not an error, the `if` is a
plain branch with no doubt. The proof is a parameter, result or `var`
declared with a type that is not an interface, or a name bound to a
composite literal, `&T{}`, a func or basic literal, or a call of
`recover()`, `new(...)` or `make(...)`. For any other name, the `if`
counts as a branch and the analyzer reports a doubt.

When `error_check` is not configured for the file, an error check counts
as a `conditional_branch`. When it is configured with an `applies_to`
that skips the side of the unit, an error check counts nothing there.

### Coupling

- An unqualified name resolves in the package, then in the packages of
  dot imports. A local, a parameter, a field, a type parameter or a local
  type with the same name is not a reference.
- A qualified name `q.X` resolves through the import that binds `q`. An
  alias binds its alias. Without an alias, an import of a project package
  binds the name of its package clause, read from its files that are not
  an external test package (`package x_test`) and not built only with the
  `ignore` tag (`//go:build ignore`). An import of any other package binds
  the name that goimports assumes for the path: `gopkg.in/yaml.v3` binds
  `yaml` and `github.com/jackc/pgx/v5` binds `pgx`.
- A package is internal when it is in the module of the nearest `go.mod`
  or under a prefix of `internal_coupling.packages`.
- A package outside the project is standard library when the first
  element of its path has no dot, as the go command decides. All other
  packages are third-party, `golang.org/x/...` included.

### Uncovered constructs and doubts

The analyzer reports these constructs: `if`, `else_if`, `else`,
`error_check`, `case`, `default`, `loop`, `nested_loop`,
`logical_operator`, `function_argument`, `project_type`,
`project_function`, `embedding`, `defer` and `recover` (each call of
the predeclared `recover()`). The rule of `function_argument` names
`defer`, so it covers `defer`. No item names `recover`, so the report
lists it until the team decides. The rule of `contextual_coupling` covers
embedding.

| Doubt construct | Counts as | Would count as | Question |
| --- | --- | --- | --- |
| `error_check` | `conditional_branch` | `error_check` | is `<name>` an error? The if has the error_check shape, but without types `<name>` cannot be proven an error. The if counts as a conditional_branch, and would be an error_check if `<name>` is an error |
| `function_argument` | nothing | `function_argument` | is `<argument>` a method value? The package declares a method of that name, but without types the receiver cannot be proven |
| `unresolved_import` | nothing | `contextual_coupling` | internal import `"<path>"` has no package in the project: is it excluded or generated? |
| `nested_loop` | nothing | `nested_loop` | is this loop nested? A loop encloses the func literal the loop runs in, but a func literal is a function of its own, so the loop is not counted as a nested_loop |

A doubt is listed only when its answer could change the ICP: the item it
would count as is configured for the file, and gives the unit other points
than the item it counts as now. So with `conditional_branch` and
`error_check` at the same points, the `error_check` doubt is not listed.

### Known limitations

- No type checking. A selector argument `x.M` whose receiver type is
  unknown, such as a call result or a nested selector, is a doubt when the
  package declares a method `M` and none of its structs a field `M`. A
  selector on a struct of the project that embeds nothing and lacks the
  method is a field, with no doubt.
- A function or method value of the standard library or of a third-party
  package passed by name, such as `unicode.ToUpper` in
  `strings.Map(unicode.ToUpper, s)`, is not counted and raises no doubt.
- A package-level `var` of func type declared in another file, and a field
  of func type, do not count when passed by name.
- The analyzer trusts the `err` and `...Err` naming convention.
- An import of a package outside the project whose package clause
  differs from the name assumed for its path, and that has no alias, does
  not resolve.
- `import "C"` is standard library, because its path has no dot.
- With `--explain`, the span of an `else` is its block, because `go/ast`
  keeps no position for the keyword.

package kotlin

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// ancestorRules exercises every rule that reads the nodes around the one it
// counts: else-if chains, loop nesting across lambdas, anonymous functions,
// `when` arms and type bodies, trailing lambdas, the owner of a supertype
// and interface properties.
const ancestorRules = `fun branches(x: Int): Int {
    if (x > 1) { return 1 } else if (x > 0) { return 2 } else /* last */ { return 3 }
}
fun nestedIf(x: Int) = if (x > 0) { if (x > 1) 1 else 2 } else 3
fun loops(n: Int, xs: List<Int>) {
    for (a in xs) { while (n > 0) { do { } while (false) } }
    while (n > 0) { xs.forEach { for (b in xs) { run { while (true) { } } } } }
    for (c in xs) { val f = fun() { while (true) { } } }
    for (d in xs) { fun local() { while (true) { } } }
    for (e in xs) { when (e) { 1 -> { while (true) { } } else -> { } } }
    for (g in xs) { object : Runnable { override fun run() { for (h in xs) { } } } }
    run { for (i in xs) { } }
}
fun calls(xs: List<Int>, p: (Int) -> Boolean) {
    repeat(3) { }
    xs.fold(0) { acc, x -> acc + x }
    xs.filter(p)
    xs.map { it }.filter(p)
    with(xs) { forEach { } }
}
open class Base
interface Port
interface Wide : Port
class Impl : Base(), Port {
    val made = object : Port { }
    init { for (j in 1..2) { } }
    constructor(k: Int) : super() { for (l in 1..k) { } }
    var size: Int = 0
        get() { for (m in 1..2) { }; return field }
}
object Single : Port
interface Shape {
    val name: String
    val area: Int get() = 1
    val cached by lazy { 1 }
}
class Holder(val a: Int, b: Int) {
    fun f() {
        val d = 2
        for ((k, v) in mapOf(1 to 2)) { }
    }
}
`

// TestRulesThatReadAncestorsKeepTheirOutput pins every occurrence, doubt
// and sighting of ancestorRules.
func TestRulesThatReadAncestorsKeepTheirOutput(t *testing.T) {
	want := `
unit src/Inline.kt (outside types)
  stdlib_coupling 1:17-1:20 x1 kotlin.Int
  conditional_branch 2:5-2:7 x1
  conditional_branch 2:34-2:36 x1
  conditional_branch 2:63-2:73 x1
  conditional_branch 4:24-4:26 x1
  conditional_branch 4:37-4:39 x1
  conditional_branch 4:50-4:54 x1
  conditional_branch 4:59-4:63 x1
  stdlib_coupling 5:23-5:32 x1 kotlin.collections.List
  loop 6:5-6:8 x1
  local_variable 6:10-6:11 x1
  loop 6:21-6:26 x1
  nested_loop 6:21-6:26 x1
  loop 6:37-6:39 x1
  nested_loop 6:37-6:39 x1
  loop 7:5-7:10 x1
  function_argument 7:32-7:78 x1
  loop 7:34-7:37 x1
  local_variable 7:39-7:40 x1
  function_argument 7:54-7:74 x1
  loop 7:56-7:61 x1
  loop 8:5-8:8 x1
  local_variable 8:10-8:11 x1
  local_variable 8:21-8:55 x1
  loop 8:37-8:42 x1
  loop 9:5-9:8 x1
  local_variable 9:10-9:11 x1
  loop 9:35-9:40 x1
  loop 10:5-10:8 x1
  local_variable 10:10-10:11 x1
  switch_case 10:32-10:33 x1
  loop 10:39-10:44 x1
  nested_loop 10:39-10:44 x1
  switch_case 10:58-10:62 x1
  loop 11:5-11:8 x1
  local_variable 11:10-11:11 x1
  stdlib_coupling 11:30-11:38 x1 java.lang.Runnable
  loop 11:62-11:65 x1
  local_variable 11:67-11:68 x1
  function_argument 12:9-12:30 x1
  loop 12:11-12:14 x1
  local_variable 12:16-12:17 x1
  stdlib_coupling 14:38-14:45 x1 kotlin.Boolean
  function_argument 15:15-15:18 x1
  function_argument 16:16-16:37 x1
  function_argument 18:12-18:18 x1
  function_argument 19:14-19:29 x1
  function_argument 19:24-19:27 x1
unit Base
unit Port
unit Wide
unit Impl
  local_variable 25:5-25:33 x1
  loop 26:12-26:15 x1
  local_variable 26:17-26:18 x1
  stdlib_coupling 27:20-27:23 x1 kotlin.Int
  loop 27:37-27:40 x1
  local_variable 27:42-27:43 x1
  local_variable 28:5-29:52 x1
  loop 29:17-29:20 x1
  local_variable 29:22-29:23 x1
unit Single
unit Shape
  stdlib_coupling 33:15-33:21 x1 kotlin.String
  local_variable 34:5-34:28 x1
  stdlib_coupling 34:15-34:18 x1 kotlin.Int
  local_variable 35:5-35:29 x1
  function_argument 35:24-35:29 x1
unit Holder
  local_variable 37:14-37:24 x1
  stdlib_coupling 37:21-37:24 x1 kotlin.Int
  local_variable 39:9-39:18 x1
  loop 40:9-40:12 x1
  local_variable 40:14-40:20 x1
doubt nested_loop 7:34
doubt nested_loop 7:56
doubt nested_loop 8:37
sight if 2:5
sight else_if 2:34
sight else 2:63
sight if 4:24
sight else 4:59
sight if 4:37
sight else 4:50
sight loop 6:5
sight loop 6:21
sight nested_loop 6:21
sight loop 6:37
sight nested_loop 6:37
sight loop 7:5
sight function_argument 7:32
sight loop 7:34
sight function_argument 7:54
sight loop 7:56
sight loop 8:5
sight loop 8:37
sight loop 9:5
sight loop 9:35
sight loop 10:5
sight case 10:32
sight loop 10:39
sight nested_loop 10:39
sight default 10:58
sight loop 11:5
sight anonymous_class 11:21
sight loop 11:62
sight function_argument 12:9
sight loop 12:11
sight function_argument 15:15
sight function_argument 16:16
sight higher_order_iteration 17:8
sight higher_order_iteration 18:19
sight function_argument 18:12
sight function_argument 19:14
sight function_argument 19:24
sight interface_extends 23:18
sight extends_class 24:14
sight anonymous_class 25:16
sight loop 26:12
sight loop 27:37
sight loop 29:17
sight implements 31:17
sight function_argument 35:24
sight loop 40:9
sight implements 24:22
`
	assert.Equal(t, strings.TrimPrefix(want, "\n"), dump(measure(t, ancestorRules)))
}

// dump lists what res counts, doubts and sights, one line each, in the
// order the analyzer reports them.
func dump(res analyze.FileResult) string {
	var b strings.Builder
	for _, u := range res.Units {
		fmt.Fprintf(&b, "unit %s\n", u.Name)
		for _, o := range u.Occurrences {
			fmt.Fprintf(&b, "  %s %d:%d-%d:%d x%d", o.Item, o.Line, o.Col, o.EndLine, o.EndCol, o.Count)
			if o.Key != "" {
				fmt.Fprintf(&b, " %s", o.Key)
			}
			b.WriteString("\n")
		}
		for _, d := range u.Doubts {
			fmt.Fprintf(&b, "  doubt %s %d:%d\n", d.Construct, d.Line, d.Col)
		}
		for _, s := range u.Sightings {
			fmt.Fprintf(&b, "  sight %s %d:%d\n", s.Construct, s.Line, s.Col)
		}
	}
	for _, d := range res.Doubts {
		fmt.Fprintf(&b, "doubt %s %d:%d\n", d.Construct, d.Line, d.Col)
	}
	for _, s := range res.Sightings {
		fmt.Fprintf(&b, "sight %s %d:%d\n", s.Construct, s.Line, s.Col)
	}
	return b.String()
}

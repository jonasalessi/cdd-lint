package java

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// ancestorRules exercises every rule that reads the nodes around the one it
// counts: else-if chains, loop nesting across lambdas and type bodies, the
// owner of a variable declarator and record components.
const ancestorRules = `class Sample {
  int f(int x) {
    if (x > 1) { return 1; } else if (x > 0) { return 2; } else /* last */ { return 3; }
  }
  int g(int x) {
    if (x > 0) { if (x > 1) { return 1; } else { return 2; } } else { return 3; }
  }
  void loops(int n) {
    for (;;) { while (n > 0) { do { } while (false); } }
    while (n > 0) { Runnable r = () -> { for (;;) { } Runnable q = () -> { while (true) { } }; }; }
    for (;;) { new Thread() { public void run() { for (;;) { } } }; }
    for (;;) { class Local { void m() { while (true) { } } } }
    Runnable top = () -> { for (;;) { } };
  }
  static { for (;;) { } }
  int a = 1, b;
  void vars(int p) {
    int c = 0;
    for (int i = 0; ; ) { }
    try (var r = open()) { } catch (Exception e) { }
    java.util.function.IntConsumer l = (q) -> { int z; };
  }
  interface K { int C = 1; }
  record P(int x, int y) { P { } void m(int z) { } }
}
`

// TestRulesThatReadAncestorsKeepTheirOutput pins every occurrence, doubt
// and sighting of ancestorRules.
func TestRulesThatReadAncestorsKeepTheirOutput(t *testing.T) {
	want := `
unit Sample
  conditional_branch 3:5-3:7 x1
  conditional_branch 3:35-3:37 x1
  conditional_branch 3:60-3:64 x1
  conditional_branch 6:5-6:7 x1
  conditional_branch 6:18-6:20 x1
  conditional_branch 6:43-6:47 x1
  conditional_branch 6:64-6:68 x1
  loop 9:5-9:8 x1
  loop 9:16-9:21 x1
  nested_loop 9:16-9:21 x1
  loop 9:32-9:34 x1
  nested_loop 9:32-9:34 x1
  loop 10:5-10:10 x1
  stdlib_coupling 10:21-10:29 x1 java.lang.Runnable
  local_variable 10:30-10:97 x1
  loop 10:42-10:45 x1
  local_variable 10:64-10:94 x1
  loop 10:76-10:81 x1
  loop 11:5-11:8 x1
  stdlib_coupling 11:20-11:26 x1 java.lang.Thread
  loop 11:51-11:54 x1
  loop 12:5-12:8 x1
  loop 12:41-12:46 x1
  local_variable 13:14-13:42 x1
  loop 13:28-13:31 x1
  loop 15:12-15:15 x1
  local_variable 16:7-16:12 x1
  local_variable 16:14-16:15 x1
  local_variable 18:9-18:14 x1
  loop 19:5-19:8 x1
  local_variable 19:14-19:19 x1
  exception_handling 20:5-20:8 x1
  local_variable 20:10-20:24 x1
  exception_handling 20:30-20:35 x1
  stdlib_coupling 20:37-20:46 x1 java.lang.Exception
  stdlib_coupling 21:5-21:35 x1 java.util.function.IntConsumer
  local_variable 21:36-21:57 x1
  local_variable 21:53-21:54 x1
  local_variable 23:21-23:26 x1
  local_variable 24:12-24:17 x1
  local_variable 24:19-24:24 x1
doubt nested_loop 10:42
doubt nested_loop 10:76
sight if 3:5
sight else_if 3:35
sight else 3:60
sight if 6:5
sight else 6:64
sight if 6:18
sight else 6:43
sight loop 9:5
sight loop 9:16
sight nested_loop 9:16
sight loop 9:32
sight nested_loop 9:32
sight loop 10:5
sight loop 10:42
sight loop 10:76
sight loop 11:5
sight anonymous_class 11:20
sight loop 11:51
sight loop 12:5
sight loop 12:41
sight loop 13:28
sight loop 15:12
sight loop 19:5
sight try 20:5
sight catch 20:30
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

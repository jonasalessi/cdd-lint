package typescript

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// ancestorRules exercises every rule that reads the nodes around the one it
// counts: else-if chains, loop nesting across functions, and the scopes
// that local declarations, parameters and type parameters hide imported
// names in.
const ancestorRules = `import { Order, Plan, makeOrder } from "./models/order";
import * as models from "./models/order";

export function branches(x: number): number {
  if (x > 1) { return 1; } else if (x > 0) { return 2; } else { return 3; }
}

export function nestedIf(x: number): number {
  if (x > 0) { if (x > 1) { return 1; } else { return 2; } } else { return 3; }
}

export function loops(m: number[][]) {
  for (const r of m) { while (r.length) { do { } while (false); } }
  for (const r of m) { r.forEach((x) => { for (let i = 0; i < x; i++) { for (;;) { break; } } }); }
  m.forEach(function () { while (false) {} });
  for (const k in m) { class Local { run() { for (;;) { break; } } } }
}

export function scopes(o: Order, xs: number[]) {
  { const Order = 1; void Order; }
  const keep: Order = o;
  function inner(Plan: number) { return Plan; }
  class Made extends Order {}
  interface Shape<Order> { o: Order }
  type Alias<Plan> = Plan;
  try { void keep; } catch (Plan) { void Plan; }
  for (const Order of xs) { void Order; }
  xs.forEach((Plan) => Plan);
  xs.map(inner).map(makeOrder).map(o.id as any);
  const pick = <Order,>(v: Order): Order => v;
  return [Plan.Gold, models.Plan.Silver, new Made(), pick(1)];
}

export class Outer<Plan> extends models.Order {
  method<Order>(v: Order): Plan | Order { return v as any; }
}

export class Plain extends Order {}

export function args(xs: number[], cb: (n: number) => void, n: number, u) {
  xs.forEach(cb); xs.push(n); xs.forEach(u);
  { type Fn = () => void; const g: Fn = () => {}; xs.forEach(g); }
}
`

// TestRulesThatReadAncestorsKeepTheirOutput pins every occurrence and
// uncovered entry of ancestorRules.
func TestRulesThatReadAncestorsKeepTheirOutput(t *testing.T) {
	want := `
unit src/a.ts (outside types)
  conditional_branch 5:3-5:5 x1
  conditional_branch 5:33-5:35 x1
  conditional_branch 5:58-5:62 x1
  conditional_branch 9:3-9:5 x1
  conditional_branch 9:16-9:18 x1
  conditional_branch 9:41-9:45 x1
  conditional_branch 9:62-9:66 x1
  loop 13:3-13:6 x1
  local_variable 13:14-13:15 x1
  loop 13:24-13:29 x1
  nested_loop 13:24-13:29 x1
  loop 13:43-13:45 x1
  nested_loop 13:43-13:45 x1
  loop 14:3-14:6 x1
  local_variable 14:14-14:15 x1
  function_argument 14:34-14:96 x1
  loop 14:43-14:46 x1
  local_variable 14:52-14:57 x1
  loop 14:73-14:76 x1
  nested_loop 14:73-14:76 x1
  function_argument 15:13-15:45 x1
  loop 15:27-15:32 x1
  loop 16:3-16:6 x1
  local_variable 16:14-16:15 x1
  loop 16:46-16:49 x1
  contextual_coupling 19:27-19:32 x1 src/models/order.ts#Order
  local_variable 20:11-20:20 x1
  local_variable 21:9-21:24 x1
  inheritance 23:22-23:27 x1
  exception_handling 26:3-26:6 x1
  exception_handling 26:22-26:27 x1
  loop 27:3-27:6 x1
  local_variable 27:14-27:19 x1
  function_argument 28:14-28:28 x1
  function_argument 29:10-29:15 x1
  function_argument 29:21-29:30 x1
  local_variable 30:9-30:46 x1
  contextual_coupling 31:11-31:15 x1 src/models/order.ts#Plan
  local_variable 42:33-42:49 x1
  function_argument 42:62-42:63 x1
unit Outer
  contextual_coupling 34:34-34:46 x1 src/models/order.ts#Order
  inheritance 34:34-34:46 x1
unit Plain
  contextual_coupling 38:28-38:33 x1 src/models/order.ts#Order
  inheritance 38:28-38:33 x1
uncovered function_argument doubt x2 src/a.ts:41
uncovered nested_loop doubt x2 src/a.ts:14
`
	r := measure(t, config.UnitType, withModels(map[string]string{"src/a.ts": ancestorRules}))
	assert.Equal(t, strings.TrimPrefix(want, "\n"), r.dump("src/a.ts"))
}

// dump lists the occurrences of the units of path and every uncovered
// entry, one line each, in the order the run reports them.
func (r run) dump(path string) string {
	var b strings.Builder
	for _, f := range r.result.Files {
		if f.Path != path {
			continue
		}
		for _, u := range f.Units {
			fmt.Fprintf(&b, "unit %s\n", u.Name)
			for _, o := range u.Occurrences {
				fmt.Fprintf(&b, "  %s %d:%d-%d:%d x%d", o.Item, o.Line, o.Col, o.EndLine, o.EndCol, o.Count)
				if o.Key != "" {
					fmt.Fprintf(&b, " %s", o.Key)
				}
				b.WriteString("\n")
			}
		}
	}
	for _, u := range r.result.Uncovered {
		fmt.Fprintf(&b, "uncovered %s %s x%d %s:%d\n", u.Construct, u.Reason, u.Count, u.Example.Path, u.Example.Line)
	}
	return b.String()
}

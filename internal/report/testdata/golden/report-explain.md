# cdd check

Root: `/projects/shop`

## Violations

| Unit | Kind | Location | Side | ICPs | Limit | Status |
| --- | --- | --- | --- | --- | --- | --- |
| `CheckoutService` | class | `src/checkout.ts:12:1` | production | 9 | 7 | violation |

Items:

- `CheckoutService` — conditional_branch 4×1=4, logical_operator 1×1=1, optional_chaining 3×0=0, contextual_coupling 2×2=4
  - `src/checkout.ts:14:5-14:9 conditional_branch +1`
  - `src/checkout.ts:15:9-15:13 contextual_coupling +2`
  - `src/checkout.extra.ts:3:3-3:7 conditional_branch +1`

## At limit

| Unit | Kind | Location | Side | ICPs | Limit | Status |
| --- | --- | --- | --- | --- | --- | --- |
| `src/checkout.ts (outside types)` | outside_types | `src/checkout.ts:3:1` | production | 7 | 7 | at_limit |

Items:

- `src/checkout.ts (outside types)` — conditional_expression 3×1=3, function_argument 4×1=4

## Units

| Unit | Kind | Location | Side | ICPs | Limit | Status |
| --- | --- | --- | --- | --- | --- | --- |
| `src/money.test.ts` | file | `src/money.test.ts:1:1` | test | 0 | 10 | ok |
| `Money` | class | `src/money.ts:1:1` | production | 2 | 7 | ok |

Items:

- `src/money.test.ts` — none
- `Money` — conditional_branch 2×1=2

## Uncovered

- not_covered: `typescript decorator count=2 example=src/checkout.ts:11`
- doubt: `typescript logical_assignment count=1 example=src/money.ts:4 question="Is &&= a logical operator?"`

Warnings in `src/checkout.ts`:

- `unsupported syntax at 42:7, unit skipped`

## Summary

Violations block this run.

4 units analyzed, 1 over limit, 1 at limit, elapsed 1.234s.

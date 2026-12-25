# cdd check

Root: `/root\x1b[2J`

## Violations

| Unit | Kind | Location | Side | ICPs | Limit | Status |
| --- | --- | --- | --- | --- | --- | --- |
| `Name\x1b[2J` | class | `file\x1b[2J:12:1` | production | 9 | 7 | violation |

Items:

- `Name\x1b[2J` — conditional_branch 4×1=4, logical_operator 1×1=1, optional_chaining 3×0=0, contextual_coupling 2×2=4
  - `occ\x1b[2J:14:5-14:9 conditional_branch +1`
  - `src/checkout.ts:15:9-15:13 contextual_coupling +2`
  - `src/checkout.extra.ts:3:3-3:7 conditional_branch +1`

## Uncovered

- not_covered: `typescript decorator count=2 example=example\x1b[2J:11`
- doubt: `typescript logical_assignment count=1 example=src/money.ts:4 question="Is &&= a logical operator?"`

## Warnings

- `run\x1b[2J`

Warnings in `file\x1b[2J`:

- `warn\x1b[2J`

## Summary

Violations block this run.

1 units analyzed, 1 over limit, 0 at limit, elapsed 1.234s.

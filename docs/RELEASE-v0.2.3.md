# sulpher v0.2.3 — Release Notes

**Released:** 2026-06-13
**Baseline:** v0.2.0

This document covers the full v0.2.x patch series (v0.2.1, v0.2.2, v0.2.3).
All fixes were driven by integration feedback from the xolu project
(github.com/ha1tch/xolu), which embeds sulpher as its Cypher parser and executor.

---

## What's fixed

### Silent wrong results — highest priority

**`=~` produced the wrong AST node type** *(v0.2.1)*

The regex match operator `=~` was registered to the generic infix parser,
producing `*ast.InfixExpression{Operator: "=~"}` instead of the documented
`*ast.StringPredicate`. Any executor implementing `=~` via `StringPredicate`
received silent wrong results — the predicate was never evaluated.

`=~` now correctly produces `*ast.StringPredicate{Predicate: "=~"}`, consistent
with `STARTS WITH`, `ENDS WITH`, and `CONTAINS`.

> **Migration:** if your executor handles `=~` via `*ast.InfixExpression`, move
> that logic to the `*ast.StringPredicate` case.

**`NOT =~` misparsed** *(v0.2.1)*

`WHERE NOT n.name =~ 'pattern'` fell through to the generic NOT fallback,
producing `NOT (n.name)` with the right-hand operand silently discarded.
Fixed by adding `=~` to the `NOT`-infix dispatch.

**`!=` silently produced a broken AST** *(v0.2.1)*

The lexer emitted `!` and `=` as two separate tokens. The Pratt engine stopped
the expression before `!`, discarding `!=` and the right-hand operand entirely.
`WHERE n.age != 5` was parsed as `WHERE n.age` with no error.

`!=` now emits `NEQ` — identical in token type, precedence, and parse function
to `<>`.

**`allShortestPaths` flag discarded** *(v0.2.2)*

`parsePatternPart` returned the inner `*ast.PatternPart` from a
`ShortestPathExpression` without propagating the `All` flag.
`shortestPath(…)` and `allShortestPaths(…)` were indistinguishable in the AST,
making it impossible for any executor to dispatch to a different algorithm.

`PatternPart` now carries an `All bool` field (`true` for `allShortestPaths`).
`PatternPart.String()` updated to round-trip the `allShortestPaths(…)` wrapper
correctly.

**`[*n]` exact hop count indistinguishable from `[*n..]`** *(v0.2.2)*

Both `[*3]` and `[*3..]` produced `RangeMin=3, RangeMax=nil`. Executors were
forced to treat all single-integer ranges as open-ended, silently over-matching.

The five variable-length forms now produce distinct ASTs:

| Syntax    | `RangeMin` | `RangeMax` | Meaning          |
|-----------|-----------|-----------|------------------|
| `[*]`     | nil       | nil       | Any hop count    |
| `[*3]`    | 3         | 3         | Exactly 3 hops   |
| `[*3..]`  | 3         | nil       | At least 3 hops  |
| `[*..5]`  | nil       | 5         | At most 5 hops   |
| `[*3..5]` | 3         | 5         | Between 3 and 5  |

Executors should interpret `RangeMin == RangeMax && RangeMax != nil` as an
exact hop count.

---

### Walk / Inspector — public API correctness

**`Walk` missing four expression node types** *(v0.2.1)*

`*ast.StringPredicate`, `*ast.InExpression`, `*ast.IsNullExpression`, and
`*ast.ShortestPathExpression` were absent from `Walk`'s type switch. Tools
built on `Walk` or `Inspector` silently skipped all string predicates
(`STARTS WITH`, `ENDS WITH`, `CONTAINS`, `=~`), all `IN`/`NOT IN` expressions,
all `IS NULL`/`IS NOT NULL` expressions, and shortest-path expressions in
expression position — covering the majority of WHERE clause predicates in
real-world queries.

All four cases now handled. `Inspector` picks them up automatically.

---

### Error quality

**Inverted hop range `[*n..m]` where n > m rejected** *(v0.2.3)*

Previously accepted silently, producing an AST that no executor could satisfy.
The parser now emits `invalid hop range: min N > max M` with accurate line and
column position. Negative hop counts are also rejected.

**`exists()` with property argument gives actionable error** *(v0.2.3)*

`exists(n.prop)` produced a confusing parse cascade. It now emits:

```
exists() with a property argument is not supported;
use IS NOT NULL instead: e.g. `n.prop IS NOT NULL`
```

The parser recovers cleanly. `EXISTS { pattern }` and `EXISTS { MATCH … }` are
unaffected.

**Empty `RETURN` clause rejected** *(v0.2.3)*

`MATCH (n) RETURN` with no items, no star, and no `DISTINCT` was silently
accepted. The parser now emits `RETURN clause must have at least one item`.
Valid forms (`RETURN n`, `RETURN *`, `RETURN DISTINCT n`) and write queries
without a `RETURN` clause (`CREATE`, `MERGE`, etc.) are unaffected.

---

## Patch release index

| Version | Date | Key changes |
|---------|------|-------------|
| v0.2.1 | 2026-06-13 | `=~` AST type, `NOT =~`, `!=`, `Walk` missing cases |
| v0.2.2 | 2026-06-13 | `allShortestPaths` flag, `[*n]` hop count |
| v0.2.3 | 2026-06-13 | Inverted hop range, `exists()` error, empty `RETURN` |

---

## Upgrading from v0.2.0

The only breaking change in this series affects executors handling `=~`:

```go
// Before v0.2.1 — =~ arrived here
case *ast.InfixExpression:
    if expr.Operator == "=~" {
        // regex match
    }

// After v0.2.1 — =~ arrives here
case *ast.StringPredicate:
    if expr.Predicate == "=~" {
        // regex match
    }
```

All other changes are additive (new struct fields, new error cases) or correct
previously silent wrong behaviour. No other API changes.

---

## Corpus

The integration test corpus grew from 250 to 287 queries across 48 files.
Pass rate remains 100%.

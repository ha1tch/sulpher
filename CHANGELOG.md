# Changelog

All notable changes to sulpher are documented here.

Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

---

## [0.2.4] — 2026-06-13

Patch release. Fixes `CountStar.String()` misleading output reported by the xolu project.

### Fixed

- **`CountStar.String()` returned `"count(*)"` instead of `"*"`** — `CountStar`
  represents only the star argument inside `count(*)`; the surrounding `FunctionCall`
  provides the `count(…)` wrapper. The incorrect `String()` caused `FunctionCall.String()`
  to produce `"count(count(*))"` for any `count(*)` expression, breaking logging,
  round-trip tests, and diagnostic output. AST structure and execution were unaffected.
  Fixed by changing `CountStar.String()` to return `"*"`.

### Migration note

Code that string-matches against `CountStar.String()` output expecting `"count(*)"`
must be updated to expect `"*"`. Matching against `FunctionCall.String()` output
for a count-star expression now correctly returns `"count(*)"`.

## [0.2.3] — 2026-06-13

Patch release. Error quality improvements from the xolu integration report.

### Fixed

- **`exists()` property form gives actionable error** — calling `exists(n.prop)`
  previously produced a confusing parse cascade. It now emits a single clear
  error: `exists() with a property argument is not supported; use IS NOT NULL
  instead`. The parser recovers cleanly by consuming to the closing `)`. The
  subquery forms `EXISTS { pattern }` and `EXISTS { MATCH … }` are unaffected.
- **Inverted hop range `[*n..m]` where n > m now produces an error** — previously
  accepted silently, producing an AST that no executor could satisfy. The parser
  now emits `invalid hop range: min N > max M` with accurate line and column
  position. Negative hop counts are also rejected.
- **Empty `RETURN` clause now produces an error** — `MATCH (n) RETURN` (no items,
  no star, no DISTINCT) was accepted silently. The parser now emits `RETURN clause
  must have at least one item`. Valid forms (`RETURN n`, `RETURN *`,
  `RETURN DISTINCT n`) are unaffected. Write queries without RETURN (`CREATE`,
  `MERGE`, etc.) are also unaffected.

## [0.2.2] — 2026-06-13

Patch release. Fixes two AST correctness issues reported by the xolu project.

### Fixed

- **`[*n]` exact hop count indistinguishable from `[*n..]`** — both forms produced
  `RangeMin=n, RangeMax=nil`, making exact hop counts impossible to implement in
  an executor. `[*3]` now produces `RangeMin=3, RangeMax=3`; `[*3..]` produces
  `RangeMin=3, RangeMax=nil`. Executors should interpret `RangeMin == RangeMax &&
  RangeMax != nil` as an exact hop count. All other forms unchanged: `[*]` gives
  `nil/nil`, `[*3..5]` gives `3/5`, `[*..5]` gives `nil/5`.
- **`allShortestPaths` `All` flag discarded** — `parsePatternPart` returned the
  inner `*ast.PatternPart` from `ShortestPathExpression` without propagating the
  `All` flag, making `shortestPath` and `allShortestPaths` indistinguishable in the
  AST. `PatternPart` now carries an `All bool` field. `PatternPart.String()` also
  updated to round-trip `allShortestPaths(...)` correctly.

### Changed

- `ast.PatternPart` has a new `All bool` field. Existing code that constructs or
  pattern-matches `PatternPart` values is unaffected (zero value is `false`,
  matching previous behaviour for `shortestPath`).

## [0.2.1] — 2026-06-13

Patch release. Fixes three correctness issues reported by the xolu project.

### Fixed

- **`=~` wrong AST node type** — regex match operator was registered as
  `parseInfixExpression`, producing `*ast.InfixExpression` with `Operator = "=~"`
  instead of the documented `*ast.StringPredicate`. Any executor implementing
  `=~` via `StringPredicate` received silent wrong results. Fixed by re-registering
  `TILDE_EQ` to `parseStringPredicateInfix`. **Breaking change for executors:**
  move `=~` handling from `InfixExpression` to `StringPredicate`.
- **`NOT =~` misparsed** — `WHERE NOT n.name =~ 'pattern'` fell through to the
  generic NOT fallback, producing `NOT (n.name)` with the operand discarded.
  Fixed by adding `token.TILDE_EQ` to `parseNotInfixExpression`.
- **`!=` silently produced broken AST** — lexer emitted `!` and `=` as separate
  tokens; Pratt engine stopped before `!`, discarding `!= rhs` entirely.
  `WHERE n.age != 5` was parsed as `WHERE n.age`. Fixed: `!=` now emits `NEQ`,
  identical in behaviour to `<>`.
- **`Walk` missing four expression node types** — `*ast.StringPredicate`,
  `*ast.InExpression`, `*ast.IsNullExpression`, and `*ast.ShortestPathExpression`
  were absent from `Walk`'s type switch. Tools using `Walk` or `Inspector`
  silently skipped all string predicates, `IN`/`NOT IN`, `IS NULL`/`IS NOT NULL`,
  and shortest-path expressions in expression position.

### Migration note

Executors handling `=~` via `*ast.InfixExpression` with `Operator == "=~"` must
move that logic to the `*ast.StringPredicate` case (`Predicate == "=~"`).

## [0.2.0] — 2026-06-11

### Added

**Parser — new clause forms**
- `CALL {} ` subquery block (Neo4j 5+): `CALL (var1, var2) { query }` with explicit variable scope clause; `IN TRANSACTIONS [OF n ROWS]` and `IN n CONCURRENT TRANSACTIONS` variants; deprecated implicit-scope form also accepted
- `LOAD CSV [WITH HEADERS] FROM expr AS var [FIELDTERMINATOR expr]` (openCypher 9)
- `FINISH` clause (Cypher 25): terminates a query without returning rows

**Parser — new expression forms**
- `COUNT { … }` subquery expression (Neo4j 5+): counts rows returned by inner query; distinct from `count()` aggregate
- `COLLECT { … }` subquery expression (Neo4j 5+): returns a list of values from inner query
- `reduce(acc = seed, x IN list | expr)` (openCypher 9): dedicated parser for the special accumulator syntax
- Pattern comprehension `[(a)-[r]->(b) WHERE pred | expr]` (openCypher 9): parser path added; AST node already existed
- `||` GQL string concatenation operator (Cypher 25): registered as infix at `SUM` precedence

**Parser — pattern extensions**
- Label boolean expressions (Neo4j 5+): `(n:A&B)`, `(n:A|B)`, `(n:!A)`, `(n:%)`, grouped `(n:(A|B)&!C)` in both node and relationship patterns; dedicated `parser/label.go` miniparser
- Quantified path patterns (Cypher 25): `(a)-[:T]->{2,5}(b)` after directed or undirected relationship close

**Lexer**
- Hexadecimal integer literals: `0x1A`, `0xFF` (openCypher 9)
- Octal integer literals: `0o17`, `0o777` (openCypher 9)
- `||` two-character concatenation operator
- `&` (AMPERSAND) and `!` (BANG) tokens for label boolean expressions

**Token package**
- New tokens: `AMPERSAND`, `BANG`, `CONCAT_OP`, `COLLECT`, `CONCURRENT`, `TRANSACTIONS`, `OF`, `ROWS`, `FINISH`

**Architecture**
- `parser/label.go` — label boolean expression miniparser with full `OR / AND / NOT / ATOM` precedence grammar
- `parser/subquery.go` — `CALL {}` subquery block miniparser with variable scope clause and transaction variant parsing
- Triple-lookahead (`peekPeekToken`) added to `Parser` struct for `CALL` subquery detection
- `isCallSubquery()` disambiguation: `CALL {` and `CALL (ident…) {` route to subquery parser; `CALL ident(` routes to procedure call parser
- `parseCountDispatch()` and `parseCollectDispatch()`: route `COUNT` / `COLLECT` to subquery or function call based on following token

**Tests**
- 9 new corpus files (036–044), 33 new queries covering all new features
- Corpus totals: 44 files, 250 queries, 100% pass rate

**Docs**
- `docs/COMPAT.md` updated: openCypher 9 ~95%, Neo4j Cypher 5 ~80%, Neo4j Cypher 25 ~65%

---

## [0.1.0] — 2026-06-11

Initial release.

### Added

**Lexer**
- Full openCypher 9 token set: keywords, operators, delimiters, type-system keywords
- UTF-8 source support via `unicode/utf8`
- Cypher-specific tokens: `->`, `<-`, `=~`, `..`, backtick-quoted identifiers, `$param`
- Line comments (`//`) and block comments (`/* … */`)
- Source position (line, column) on every token
- `Tokenize()` convenience function

**Parser**
- Recursive-descent clause parser with Pratt expression engine
- Triple-lookahead (`curToken`, `peekToken`) matching tsqlparser conventions
- `ParseQuery()` → `*ast.Query` root
- All openCypher 9 reading clauses: `MATCH`, `OPTIONAL MATCH`, `WITH`, `UNWIND`, `CALL … YIELD`
- All openCypher 9 writing clauses: `CREATE`, `MERGE` (with `ON CREATE/MATCH SET`), `SET` (assignment, `+=`, label), `DELETE`, `DETACH DELETE`, `REMOVE`, `FOREACH`
- Projection: `RETURN` (with `DISTINCT`, `*`, `ORDER BY`, `SKIP`, `LIMIT`)
- `UNION` / `UNION ALL`
- Full expression hierarchy: arithmetic, comparison, logical, string predicates (`STARTS WITH`, `ENDS WITH`, `CONTAINS`, `=~`), `IN`, `NOT IN`, `IS NULL`, `IS NOT NULL`
- Property access (`n.prop`), dynamic access (`n[expr]`), list slice (`list[from..to]`)
- Function calls including qualified names (`apoc.util.sleep(…)`)
- `count(*)`, `count(DISTINCT expr)`
- List literals, map literals, named parameters (`$name`)
- `CASE` (simple and searched)
- List comprehensions (`[x IN list WHERE pred | expr]`)
- Quantifier expressions: `ALL`, `ANY`, `NONE`, `SINGLE`, `FILTER`
- `EXISTS { … }` subquery in both shorthand (bare pattern) and full-clause forms
- `shortestPath(…)` / `allShortestPaths(…)`
- Keyword-as-identifier: type-system keywords (`list`, `node`, `path`, etc.) usable as variable names

**Graph pattern miniparser** (`parser/pattern.go`)
- Node patterns with labels, multiple labels, and property maps
- Directed, left-directed, and undirected relationship patterns
- Multiple relationship types with `|`
- Variable-length ranges `[*]`, `[*n]`, `[*n..m]`
- Path variable assignment `p = (a)-[…]->(b)`

**AST** (`ast/`)
- 52 node types covering the full openCypher 9 grammar surface
- `TokenLiteral()` and `String()` on every node

**Public API** (`sulpher.go`)
- `Parse(input string) (*ast.Query, []string)`
- `Tokenize(input string) []token.Token`
- Full type re-export block (all AST types accessible via `sulpher.X`)
- `Walk(v Visitor, node Node)` depth-first traversal
- `Inspector` with `FindMatchClauses`, `FindReturnClauses`, `FindFunctionCalls`, `FindParameters`, `FindNodePatterns`, `FindRelationshipPatterns`

**Tests**
- 35 corpus files, 217 queries across the full grammar surface
- 100% integration pass rate at v0.1.0
- Unit tests for all clause types and expression forms

**Docs**
- `docs/compatibility.md` — feature-by-feature coverage table across openCypher 9, Neo4j Cypher 5, and Neo4j Cypher 25

[Unreleased]: https://github.com/ha1tch/sulpher/compare/v0.2.4...HEAD
[0.2.4]: https://github.com/ha1tch/sulpher/compare/v0.2.3...v0.2.4
[0.2.3]: https://github.com/ha1tch/sulpher/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/ha1tch/sulpher/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/ha1tch/sulpher/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/ha1tch/sulpher/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/ha1tch/sulpher/releases/tag/v0.1.0

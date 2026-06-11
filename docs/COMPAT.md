# Cypher Language Compatibility

This document tracks sulpher's parsing coverage across three language layers:

| Layer | Description |
|---|---|
| **openCypher 9** | The open specification; the common subset implemented by Neo4j, Amazon Neptune, Redis Graph, SAP HANA, and others. |
| **Neo4j Cypher 5** | Neo4j's production release series (5.x). Adds subquery forms, label boolean expressions, and administration commands beyond openCypher 9. |
| **Neo4j Cypher 25** | The current Neo4j release series. Adds GQL conformance, quantified path patterns, new clause forms (`FOR`, `LET`, `FINISH`, `WHEN`, `NEXT`, `SEARCH`), and further pattern extensions. Aligns with ISO/IEC 39075 GQL. |

**Status legend**

| Symbol | Meaning |
|---|---|
| ✓ | Fully parsed; AST node produced |
| ~ | Partially parsed; known limitations noted |
| ✗ | Not parsed; will produce an error or be silently skipped |
| — | Not applicable to this layer |
| ~~dep~~ | Deprecated by the language; intentionally excluded from coverage calculation |

> **Maintenance rule:** when a parser feature is added or improved, update the row's
> sulpher column and add a note. The `sulpher` column always reflects the state of
> the current `main` branch.
>
> **Coverage calculation:** deprecated rows (`~~dep~~`) and administration/DDL rows
> are excluded from the OC9, N4J5, and N4J25 percentage calculations.

---

## Reading clauses

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `MATCH` | ✓ | ✓ | ✓ | ✓ | |
| `OPTIONAL MATCH` | ✓ | ✓ | ✓ | ✓ | |
| `MANDATORY MATCH` | ✗ | ✓ | ✓ | ✗ | Neo4j-specific; raises error rather than returning null rows |
| `WITH` | ✓ | ✓ | ✓ | ✓ | |
| `UNWIND` | ✓ | ✓ | ✓ | ✓ | |
| `WHERE` (sub-clause) | ✓ | ✓ | ✓ | ✓ | Parsed as part of MATCH, WITH, CALL |
| `ORDER BY` | ✓ | ✓ | ✓ | ✓ | |
| `SKIP` | ✓ | ✓ | ✓ | ✓ | |
| `LIMIT` | ✓ | ✓ | ✓ | ✓ | |
| `LOAD CSV` | ✓ | ✓ | ✓ | ✓ | `WITH HEADERS` and `FIELDTERMINATOR` supported |
| `USE` | ✗ | ✓ | ✓ | ✗ | Multi-database routing; Neo4j-specific |
| `FILTER` (clause form) | ✗ | ✗ | ✓ | ✗ | Cypher 25; distinct from `FILTER()` function |
| `SEARCH` | ✗ | ✗ | ✓ | ✗ | Full-text and vector search clause; Cypher 25 |

---

## Writing clauses

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `CREATE` | ✓ | ✓ | ✓ | ✓ | |
| `MERGE` | ✓ | ✓ | ✓ | ✓ | |
| `MERGE ON CREATE SET` | ✓ | ✓ | ✓ | ✓ | |
| `MERGE ON MATCH SET` | ✓ | ✓ | ✓ | ✓ | |
| `SET` (property assignment) | ✓ | ✓ | ✓ | ✓ | |
| `SET` (`+=` property merge) | ✓ | ✓ | ✓ | ✓ | |
| `SET` (label addition) | ✓ | ✓ | ✓ | ✓ | |
| `DELETE` | ✓ | ✓ | ✓ | ✓ | |
| `DETACH DELETE` | ✓ | ✓ | ✓ | ✓ | |
| `REMOVE` (property) | ✓ | ✓ | ✓ | ✓ | |
| `REMOVE` (label) | ✓ | ✓ | ✓ | ✓ | |
| `FOREACH` | ✓ | ✓ | ✓ | ✓ | |

---

## Projection and composition

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `RETURN` | ✓ | ✓ | ✓ | ✓ | |
| `RETURN DISTINCT` | ✓ | ✓ | ✓ | ✓ | |
| `RETURN *` | ✓ | ✓ | ✓ | ✓ | |
| `RETURN … AS alias` | ✓ | ✓ | ✓ | ✓ | |
| `UNION` | ✓ | ✓ | ✓ | ✓ | |
| `UNION ALL` | ✓ | ✓ | ✓ | ✓ | |
| `CALL … YIELD` (procedure) | ✓ | ✓ | ✓ | ✓ | |
| `CALL {}` (subquery block) | ✗ | ✓ | ✓ | ✓ | Explicit scope `(var1, var2)` and deprecated implicit form |
| `CALL {} IN TRANSACTIONS` | ✗ | ✓ | ✓ | ~ | Parsed; `ON ERROR` sub-options skipped |
| `FINISH` | ✗ | ✗ | ✓ | ✓ | |
| `FOR` | ✗ | ✗ | ✓ | ✗ | Iteration clause; Cypher 25 / GQL |
| `LET` | ✗ | ✗ | ✓ | ✗ | Variable binding clause; Cypher 25 / GQL |
| `WHEN` (conditional query) | ✗ | ✗ | ✓ | ✗ | Replaces `apoc.when` pattern |
| `NEXT` (sequential query) | ✗ | ✗ | ✓ | ✗ | Chains independent query parts |

---

## Subquery expressions

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `EXISTS { pattern }` | ✓ | ✓ | ✓ | ✓ | Shorthand form without `MATCH` |
| `EXISTS { MATCH … }` | ✓ | ✓ | ✓ | ✓ | Full clause form |
| `NOT EXISTS { … }` | ✓ | ✓ | ✓ | ✓ | Via `NOT` prefix |
| `COUNT { … }` | ✗ | ✓ | ✓ | ✓ | |
| `COLLECT { … }` | ✗ | ✓ | ✓ | ✓ | |

---

## Graph patterns

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| Node pattern `(n)` | ✓ | ✓ | ✓ | ✓ | |
| Node with label `(n:Label)` | ✓ | ✓ | ✓ | ✓ | |
| Node with multiple labels `(n:A:B)` | ✓ | ✓ | ✓ | ✓ | |
| Node with properties `(n {k: v})` | ✓ | ✓ | ✓ | ✓ | |
| Inline WHERE in node pattern `(n WHERE pred)` | ✓ | ✓ | ✓ | ✓ | `NodePattern.InlineWhere` field |
| Directed relationship `-[:T]->` | ✓ | ✓ | ✓ | ✓ | |
| Undirected relationship `-[:T]-` | ✓ | ✓ | ✓ | ✓ | |
| Left-directed `<-[:T]-` | ✓ | ✓ | ✓ | ✓ | |
| Relationship variable `[r:T]` | ✓ | ✓ | ✓ | ✓ | |
| Multiple types `[:A\|B\|C]` | ✓ | ✓ | ✓ | ✓ | |
| Variable-length `[*]` | ✓ | ✓ | ✓ | ✓ | |
| Variable-length bounded `[*1..5]` | ✓ | ✓ | ✓ | ✓ | |
| Path variable `p = (a)-…-(b)` | ✓ | ✓ | ✓ | ✓ | |
| `shortestPath(…)` | ✓ | ✓ | ✓ | ✓ | |
| `allShortestPaths(…)` | ✓ | ✓ | ✓ | ✓ | |
| Backtick identifiers `` `My Label` `` | ✓ | ✓ | ✓ | ✓ | |
| Label boolean `(n:A&B)` | ✗ | ✓ | ✓ | ✓ | `&`, `\|`, `!`, `%` and grouped expressions; `parser/label.go` |
| Quantified path `(a)-[:T]->{2,5}(b)` | ✗ | ✗ | ✓ | ✓ | |
| Non-linear (branching) paths | ✗ | ✗ | ✓ | ✗ | Multiple paths from a single node in one pattern |
| `REPEATABLE ELEMENTS` match mode | ✗ | ✗ | ✓ | ✗ | |
| `DIFFERENT RELATIONSHIPS` match mode | ✗ | ✗ | ✓ | ✗ | |

---

## Expressions — operators

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| Arithmetic `+ - * / % ^` | ✓ | ✓ | ✓ | ✓ | |
| Unary `- +` | ✓ | ✓ | ✓ | ✓ | |
| Comparison `= <> < > <= >=` | ✓ | ✓ | ✓ | ✓ | |
| `AND OR XOR NOT` | ✓ | ✓ | ✓ | ✓ | |
| `IN` | ✓ | ✓ | ✓ | ✓ | |
| `NOT IN` | ✓ | ✓ | ✓ | ✓ | |
| `IS NULL` / `IS NOT NULL` | ✓ | ✓ | ✓ | ✓ | |
| `STARTS WITH` / `ENDS WITH` / `CONTAINS` | ✓ | ✓ | ✓ | ✓ | |
| `NOT STARTS WITH` etc. | ✓ | ✓ | ✓ | ✓ | |
| `=~` (regex match) | ✓ | ✓ | ✓ | ✓ | |
| String concat `+` | ✓ | ✓ | ✓ | ✓ | Via infix `+` |
| String concat `\|\|` (GQL) | ✗ | ✗ | ✓ | ✓ | |
| Property access `n.prop` | ✓ | ✓ | ✓ | ✓ | |
| Dynamic access `n[expr]` | ✓ | ✓ | ✓ | ✓ | |
| List slice `list[from..to]` | ✓ | ✓ | ✓ | ✓ | |
| `IS :: TYPE` type predicate | ✗ | ✗ | ✓ | ✗ | GQL type system; `n.x IS :: INTEGER` |
| `IS NOT :: TYPE` | ✗ | ✗ | ✓ | ✗ | |

---

## Expressions — literals and parameters

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| Integer literals | ✓ | ✓ | ✓ | ✓ | |
| Float literals (decimal, scientific) | ✓ | ✓ | ✓ | ✓ | |
| Hexadecimal literals `0x1A` | ✓ | ✓ | ✓ | ✓ | |
| Octal literals `0o17` | ✓ | ✓ | ✓ | ✓ | |
| String literals (single and double quoted) | ✓ | ✓ | ✓ | ✓ | |
| String escape sequences | ✓ | ✓ | ✓ | ✓ | `\n \t \r \\ \' \"` |
| `true` / `false` | ✓ | ✓ | ✓ | ✓ | |
| `null` | ✓ | ✓ | ✓ | ✓ | |
| Named parameter `$name` | ✓ | ✓ | ✓ | ✓ | |
| Legacy parameter `{name}` | ~~dep~~ | ✗ | ✗ | ✗ | Removed in Neo4j 4.0; conflicts with map literal syntax |
| List literal `[1, 2, 3]` | ✓ | ✓ | ✓ | ✓ | |
| Map literal `{k: v}` | ✓ | ✓ | ✓ | ✓ | |

---

## Expressions — complex forms

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `CASE expr WHEN … THEN … ELSE … END` | ✓ | ✓ | ✓ | ✓ | Simple CASE |
| `CASE WHEN pred THEN … ELSE … END` | ✓ | ✓ | ✓ | ✓ | Searched CASE |
| List comprehension `[x IN list \| expr]` | ✓ | ✓ | ✓ | ✓ | |
| List comprehension with WHERE | ✓ | ✓ | ✓ | ✓ | |
| Pattern comprehension `[(a)-[r]->(b) \| expr]` | ✓ | ✓ | ✓ | ✓ | |
| `ALL(x IN list WHERE pred)` | ✓ | ✓ | ✓ | ✓ | |
| `ANY(x IN list WHERE pred)` | ✓ | ✓ | ✓ | ✓ | |
| `NONE(x IN list WHERE pred)` | ✓ | ✓ | ✓ | ✓ | |
| `SINGLE(x IN list WHERE pred)` | ✓ | ✓ | ✓ | ✓ | |
| `FILTER(x IN list WHERE pred)` | ~~dep~~ | ~~dep~~ | ~~dep~~ | ✓ | Deprecated in all layers; parsed for backwards compatibility |
| `reduce(acc = seed, x IN list \| expr)` | ✓ | ✓ | ✓ | ✓ | Dedicated parser for accumulator syntax |

---

## Functions — scalar

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `coalesce(…)` | ✓ | ✓ | ✓ | ✓ | |
| `endNode(r)` | ✓ | ✓ | ✓ | ✓ | |
| `head(list)` | ✓ | ✓ | ✓ | ✓ | |
| `id(n)` | ~~dep~~ | ~~dep~~ | ~~dep~~ | ✓ | Deprecated in all layers; use `elementId()`; parsed for backwards compatibility |
| `elementId(n)` | ✗ | ✓ | ✓ | ✓ | |
| `last(list)` | ✓ | ✓ | ✓ | ✓ | |
| `length(path)` | ✓ | ✓ | ✓ | ✓ | |
| `nullif(a, b)` | ✓ | ✓ | ✓ | ✓ | |
| `properties(n)` | ✓ | ✓ | ✓ | ✓ | |
| `randomUUID()` | ✓ | ✓ | ✓ | ✓ | |
| `size(list\|string)` | ✓ | ✓ | ✓ | ✓ | |
| `char_length(string)` | ✗ | ✗ | ✓ | ✓ | GQL alias for `size()` |
| `startNode(r)` | ✓ | ✓ | ✓ | ✓ | |
| `timestamp()` | ✓ | ✓ | ✓ | ✓ | |
| `toBoolean(x)` | ✓ | ✓ | ✓ | ✓ | |
| `toBooleanOrNull(x)` | ✓ | ✓ | ✓ | ✓ | |
| `toFloat(x)` | ✓ | ✓ | ✓ | ✓ | |
| `toFloatOrNull(x)` | ✓ | ✓ | ✓ | ✓ | |
| `toInteger(x)` | ✓ | ✓ | ✓ | ✓ | |
| `toIntegerOrNull(x)` | ✓ | ✓ | ✓ | ✓ | |
| `toString(x)` | ✓ | ✓ | ✓ | ✓ | |
| `toStringOrNull(x)` | ✓ | ✓ | ✓ | ✓ | |
| `type(r)` | ✓ | ✓ | ✓ | ✓ | |
| `valueType(expr)` | ✓ | ✓ | ✓ | ✓ | |
| `exists(n.prop)` | ~~dep~~ | ~~dep~~ | ~~dep~~ | ✓ | Deprecated; prefer `IS NOT NULL`; parsed for backwards compatibility |

Note: sulpher parses all function calls as generic `FunctionCall` AST nodes. The above
reflects whether the *syntax* parses correctly, not whether the function is executed.

---

## Functions — aggregating

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `count(*)` | ✓ | ✓ | ✓ | ✓ | |
| `count(expr)` | ✓ | ✓ | ✓ | ✓ | |
| `count(DISTINCT expr)` | ✓ | ✓ | ✓ | ✓ | |
| `count(ALL expr)` (GQL) | ✗ | ✗ | ✓ | ✗ | `ALL` keyword in aggregation context |
| `collect(expr)` | ✓ | ✓ | ✓ | ✓ | |
| `collect(DISTINCT expr)` | ✓ | ✓ | ✓ | ✓ | |
| `collect_list(expr)` (GQL alias) | ✗ | ✗ | ✓ | ✓ | |
| `avg(expr)` | ✓ | ✓ | ✓ | ✓ | |
| `max(expr)` | ✓ | ✓ | ✓ | ✓ | |
| `min(expr)` | ✓ | ✓ | ✓ | ✓ | |
| `percentileCont(expr, n)` | ✓ | ✓ | ✓ | ✓ | |
| `percentileDisc(expr, n)` | ✓ | ✓ | ✓ | ✓ | |
| `stDev(expr)` / `stDevP(expr)` | ✓ | ✓ | ✓ | ✓ | |
| `sum(expr)` | ✓ | ✓ | ✓ | ✓ | |

---

## Functions — list

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `keys(n)` | ✓ | ✓ | ✓ | ✓ | |
| `labels(n)` | ✓ | ✓ | ✓ | ✓ | |
| `nodes(path)` | ✓ | ✓ | ✓ | ✓ | |
| `range(start, end)` | ✓ | ✓ | ✓ | ✓ | |
| `range(start, end, step)` | ✓ | ✓ | ✓ | ✓ | |
| `reduce(acc = seed, x IN list \| expr)` | ✓ | ✓ | ✓ | ✓ | Dedicated parser |
| `relationships(path)` | ✓ | ✓ | ✓ | ✓ | |
| `reverse(list)` | ✓ | ✓ | ✓ | ✓ | |
| `sort(list)` | ✗ | ✓ | ✓ | ✓ | |
| `tail(list)` | ✓ | ✓ | ✓ | ✓ | |

---

## Functions — string

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `left(s, n)` | ✓ | ✓ | ✓ | ✓ | |
| `lTrim(s)` | ✓ | ✓ | ✓ | ✓ | |
| `replace(s, search, replace)` | ✓ | ✓ | ✓ | ✓ | |
| `reverse(s)` | ✓ | ✓ | ✓ | ✓ | |
| `right(s, n)` | ✓ | ✓ | ✓ | ✓ | |
| `rTrim(s)` | ✓ | ✓ | ✓ | ✓ | |
| `split(s, delim)` | ✓ | ✓ | ✓ | ✓ | |
| `substring(s, start, length)` | ✓ | ✓ | ✓ | ✓ | |
| `toLower(s)` | ✓ | ✓ | ✓ | ✓ | |
| `toUpper(s)` | ✓ | ✓ | ✓ | ✓ | |
| `trim(s)` | ✓ | ✓ | ✓ | ✓ | |

---

## Functions — mathematical (numeric)

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `abs(x)` | ✓ | ✓ | ✓ | ✓ | |
| `ceil(x)` | ✓ | ✓ | ✓ | ✓ | |
| `floor(x)` | ✓ | ✓ | ✓ | ✓ | |
| `isNaN(x)` | ✓ | ✓ | ✓ | ✓ | |
| `rand()` | ✓ | ✓ | ✓ | ✓ | |
| `round(x)` | ✓ | ✓ | ✓ | ✓ | |
| `sign(x)` | ✓ | ✓ | ✓ | ✓ | |

---

## Functions — mathematical (logarithmic / exponential)

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `e()` | ✓ | ✓ | ✓ | ✓ | Euler's number |
| `exp(x)` | ✓ | ✓ | ✓ | ✓ | |
| `log(x)` | ✓ | ✓ | ✓ | ✓ | Natural logarithm |
| `log10(x)` | ✓ | ✓ | ✓ | ✓ | |
| `sqrt(x)` | ✓ | ✓ | ✓ | ✓ | |

---

## Functions — mathematical (trigonometric)

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `acos(x)` | ✓ | ✓ | ✓ | ✓ | |
| `asin(x)` | ✓ | ✓ | ✓ | ✓ | |
| `atan(x)` | ✓ | ✓ | ✓ | ✓ | |
| `atan2(x, y)` | ✓ | ✓ | ✓ | ✓ | |
| `cos(x)` | ✓ | ✓ | ✓ | ✓ | |
| `cot(x)` | ✓ | ✓ | ✓ | ✓ | |
| `degrees(x)` | ✓ | ✓ | ✓ | ✓ | Radians → degrees |
| `haversin(x)` | ✓ | ✓ | ✓ | ✓ | Used for spherical distance calculations |
| `pi()` | ✓ | ✓ | ✓ | ✓ | |
| `radians(x)` | ✓ | ✓ | ✓ | ✓ | Degrees → radians |
| `sin(x)` | ✓ | ✓ | ✓ | ✓ | |
| `tan(x)` | ✓ | ✓ | ✓ | ✓ | |

---

## Functions — temporal

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `date(…)` | ✓ | ✓ | ✓ | ✓ | |
| `time(…)` | ✓ | ✓ | ✓ | ✓ | |
| `datetime(…)` | ✓ | ✓ | ✓ | ✓ | |
| `localtime(…)` | ✓ | ✓ | ✓ | ✓ | |
| `localdatetime(…)` | ✓ | ✓ | ✓ | ✓ | |
| `duration(…)` | ✓ | ✓ | ✓ | ✓ | |
| Temporal arithmetic `date + duration` | ✓ | ✓ | ✓ | ✓ | Via infix `+` |
| Temporal literal `date('2020-01-01')` | ✓ | ✓ | ✓ | ✓ | |
| Temporal map form `date({year: 2020})` | ✓ | ✓ | ✓ | ✓ | |

---

## Functions — spatial

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `point({x, y})` | ✓ | ✓ | ✓ | ✓ | |
| `point({latitude, longitude})` | ✓ | ✓ | ✓ | ✓ | |
| `point.distance(p1, p2)` | ✓ | ✓ | ✓ | ✓ | |
| `point.withinBBox(p, ll, ur)` | ✗ | ✓ | ✓ | ✓ | |

---

## Administration (DDL / schema)

Out of scope for a DML parser. Included for completeness; not counted in coverage percentages.

| Feature | openCypher 9 | Neo4j 5 | Neo4j 25 | sulpher | Notes |
|---|---|---|---|---|---|
| `CREATE INDEX` | ✗ | ✓ | ✓ | ✗ | |
| `DROP INDEX` | ✗ | ✓ | ✓ | ✗ | |
| `CREATE CONSTRAINT` | ✗ | ✓ | ✓ | ✗ | |
| `DROP CONSTRAINT` | ✗ | ✓ | ✓ | ✗ | |
| `SHOW INDEXES` | ✗ | ✓ | ✓ | ✗ | |
| `SHOW CONSTRAINTS` | ✗ | ✓ | ✓ | ✗ | |
| `SHOW PROCEDURES` | ✗ | ✓ | ✓ | ✗ | |
| `SHOW FUNCTIONS` | ✗ | ✓ | ✓ | ✗ | |
| `SHOW TRANSACTIONS` | ✗ | ✓ | ✓ | ✗ | |
| `CREATE DATABASE` / `DROP DATABASE` | ✗ | ✓ | ✓ | ✗ | |
| `GRANT` / `REVOKE` / `DENY` | ✗ | ✓ | ✓ | ✗ | |

---

## Coverage summary

Deprecated rows (`~~dep~~`) and administration/DDL rows are excluded.

| Layer | Estimated coverage |
|---|---|
| openCypher 9 | **100%** |
| Neo4j Cypher 5 | ~85% |
| Neo4j Cypher 25 | ~65% |

**openCypher 9** is complete. Every OC9 clause, expression form, and function parses correctly. The legacy `{name}` parameter syntax is deliberately excluded — it was removed in Neo4j 4.0 and its syntax conflicts with map literals.

**Neo4j Cypher 5** gaps — `USE` clause; `MANDATORY MATCH`; `CALL {} IN TRANSACTIONS` `ON ERROR` sub-options; `count(ALL expr)`.

**Neo4j Cypher 25** gaps — `FOR`, `LET`, `WHEN`, `NEXT` clause forms; `IS :: TYPE` / `IS NOT :: TYPE` predicates; `SEARCH` clause; non-linear/branching path patterns; `REPEATABLE ELEMENTS` and `DIFFERENT RELATIONSHIPS` match modes.

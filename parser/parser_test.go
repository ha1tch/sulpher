package parser_test

import (
	"testing"

	"github.com/ha1tch/sulpher/ast"
	"github.com/ha1tch/sulpher/lexer"
	"github.com/ha1tch/sulpher/parser"
)

func parseQuery(t *testing.T, input string) *ast.Query {
	t.Helper()
	l := lexer.New(input)
	p := parser.New(l)
	q := p.ParseQuery()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse errors for %q:\n  %v", input, errs)
	}
	return q
}

func firstClause(t *testing.T, input string) ast.Statement {
	t.Helper()
	q := parseQuery(t, input)
	if len(q.Parts) == 0 || len(q.Parts[0].Clauses) == 0 {
		t.Fatalf("no clauses parsed from %q", input)
	}
	return q.Parts[0].Clauses[0]
}

// ---------------------------------------------------------------------------
// MATCH
// ---------------------------------------------------------------------------

func TestMatch_SimpleNode(t *testing.T) {
	clause := firstClause(t, `MATCH (n) RETURN n`)
	m, ok := clause.(*ast.MatchClause)
	if !ok {
		t.Fatalf("expected MatchClause, got %T", clause)
	}
	if m.Optional {
		t.Error("expected non-optional MATCH")
	}
	if len(m.Pattern.Parts) != 1 {
		t.Fatalf("expected 1 pattern part, got %d", len(m.Pattern.Parts))
	}
}

func TestMatch_NodeWithLabel(t *testing.T) {
	clause := firstClause(t, `MATCH (n:Person) RETURN n`)
	m := clause.(*ast.MatchClause)
	part := m.Pattern.Parts[0]
	node := part.Elements[0].(*ast.NodePattern)
	if len(node.Labels) != 1 || node.Labels[0].Value != "Person" {
		t.Errorf("expected label Person, got %v", node.Labels)
	}
}

func TestMatch_RelationshipPattern(t *testing.T) {
	q := parseQuery(t, `MATCH (a)-[:KNOWS]->(b) RETURN a, b`)
	m := q.Parts[0].Clauses[0].(*ast.MatchClause)
	part := m.Pattern.Parts[0]
	if len(part.Elements) != 3 {
		t.Fatalf("expected 3 pattern elements (node-rel-node), got %d", len(part.Elements))
	}
	rel, ok := part.Elements[1].(*ast.RelationshipPattern)
	if !ok {
		t.Fatalf("expected RelationshipPattern, got %T", part.Elements[1])
	}
	if !rel.Right {
		t.Error("expected directed right relationship")
	}
	if len(rel.RelTypes) != 1 || rel.RelTypes[0].Value != "KNOWS" {
		t.Errorf("expected relationship type KNOWS, got %v", rel.RelTypes)
	}
}

func TestMatch_VariableLengthRelationship(t *testing.T) {
	q := parseQuery(t, `MATCH (a)-[r*1..3]->(b) RETURN a, b`)
	m := q.Parts[0].Clauses[0].(*ast.MatchClause)
	rel := m.Pattern.Parts[0].Elements[1].(*ast.RelationshipPattern)
	if !rel.HasRange {
		t.Error("expected HasRange to be true")
	}
	if rel.RangeMin == nil || rel.RangeMin.Value != 1 {
		t.Error("expected RangeMin = 1")
	}
	if rel.RangeMax == nil || rel.RangeMax.Value != 3 {
		t.Error("expected RangeMax = 3")
	}
}

func TestOptionalMatch(t *testing.T) {
	clause := firstClause(t, `OPTIONAL MATCH (n:Person) RETURN n`)
	m, ok := clause.(*ast.MatchClause)
	if !ok {
		t.Fatalf("expected MatchClause, got %T", clause)
	}
	if !m.Optional {
		t.Error("expected Optional = true")
	}
}

func TestMatch_WithWhere(t *testing.T) {
	q := parseQuery(t, `MATCH (n:Person) WHERE n.age > 18 RETURN n`)
	m := q.Parts[0].Clauses[0].(*ast.MatchClause)
	if m.Where == nil {
		t.Fatal("expected WHERE expression, got nil")
	}
}

// ---------------------------------------------------------------------------
// RETURN
// ---------------------------------------------------------------------------

func TestReturn_Simple(t *testing.T) {
	q := parseQuery(t, `MATCH (n) RETURN n`)
	var ret *ast.ReturnClause
	for _, c := range q.Parts[0].Clauses {
		if r, ok := c.(*ast.ReturnClause); ok {
			ret = r
		}
	}
	if ret == nil {
		t.Fatal("no RETURN clause found")
	}
	if len(ret.Items) != 1 {
		t.Fatalf("expected 1 return item, got %d", len(ret.Items))
	}
}

func TestReturn_Distinct(t *testing.T) {
	q := parseQuery(t, `MATCH (n) RETURN DISTINCT n.name`)
	ret := q.Parts[0].Clauses[1].(*ast.ReturnClause)
	if !ret.Distinct {
		t.Error("expected DISTINCT flag")
	}
}

func TestReturn_OrderSkipLimit(t *testing.T) {
	q := parseQuery(t, `MATCH (n) RETURN n.name ORDER BY n.name DESC SKIP 5 LIMIT 10`)
	ret := q.Parts[0].Clauses[1].(*ast.ReturnClause)
	if len(ret.OrderBy) != 1 {
		t.Fatalf("expected 1 ORDER BY item, got %d", len(ret.OrderBy))
	}
	if !ret.OrderBy[0].Descending {
		t.Error("expected descending sort")
	}
	if ret.Skip == nil {
		t.Error("expected SKIP expression")
	}
	if ret.Limit == nil {
		t.Error("expected LIMIT expression")
	}
}

func TestReturn_Star(t *testing.T) {
	q := parseQuery(t, `MATCH (n) RETURN *`)
	ret := q.Parts[0].Clauses[1].(*ast.ReturnClause)
	if len(ret.Items) != 1 || !ret.Items[0].Star {
		t.Error("expected RETURN *")
	}
}

// ---------------------------------------------------------------------------
// CREATE
// ---------------------------------------------------------------------------

func TestCreate_SimpleNode(t *testing.T) {
	clause := firstClause(t, `CREATE (n:Person {name: 'Alice'})`)
	c, ok := clause.(*ast.CreateClause)
	if !ok {
		t.Fatalf("expected CreateClause, got %T", clause)
	}
	if len(c.Pattern.Parts) != 1 {
		t.Fatalf("expected 1 pattern part")
	}
	node := c.Pattern.Parts[0].Elements[0].(*ast.NodePattern)
	if node.Properties == nil {
		t.Error("expected properties map")
	}
}

// ---------------------------------------------------------------------------
// MERGE
// ---------------------------------------------------------------------------

func TestMerge_Basic(t *testing.T) {
	clause := firstClause(t, `MERGE (n:Person {name: $name})`)
	_, ok := clause.(*ast.MergeClause)
	if !ok {
		t.Fatalf("expected MergeClause, got %T", clause)
	}
}

// ---------------------------------------------------------------------------
// SET / DELETE / REMOVE
// ---------------------------------------------------------------------------

func TestSet_PropertyAssignment(t *testing.T) {
	q := parseQuery(t, `MATCH (n) SET n.name = 'Bob'`)
	set, ok := q.Parts[0].Clauses[1].(*ast.SetClause)
	if !ok {
		t.Fatalf("expected SetClause, got %T", q.Parts[0].Clauses[1])
	}
	if len(set.Items) != 1 {
		t.Fatalf("expected 1 set item")
	}
}

func TestDelete_Simple(t *testing.T) {
	q := parseQuery(t, `MATCH (n) DELETE n`)
	del, ok := q.Parts[0].Clauses[1].(*ast.DeleteClause)
	if !ok {
		t.Fatalf("expected DeleteClause")
	}
	if del.Detach {
		t.Error("expected non-detach DELETE")
	}
}

func TestDetachDelete(t *testing.T) {
	q := parseQuery(t, `MATCH (n) DETACH DELETE n`)
	del, ok := q.Parts[0].Clauses[1].(*ast.DeleteClause)
	if !ok {
		t.Fatalf("expected DeleteClause")
	}
	if !del.Detach {
		t.Error("expected DETACH flag")
	}
}

// ---------------------------------------------------------------------------
// UNWIND
// ---------------------------------------------------------------------------

func TestUnwind(t *testing.T) {
	q := parseQuery(t, `UNWIND [1, 2, 3] AS x RETURN x`)
	uw, ok := q.Parts[0].Clauses[0].(*ast.UnwindClause)
	if !ok {
		t.Fatalf("expected UnwindClause")
	}
	if uw.Alias == nil || uw.Alias.Value != "x" {
		t.Error("expected alias 'x'")
	}
}

// ---------------------------------------------------------------------------
// WITH
// ---------------------------------------------------------------------------

func TestWith_Basic(t *testing.T) {
	q := parseQuery(t, `MATCH (n) WITH n RETURN n`)
	_, ok := q.Parts[0].Clauses[1].(*ast.WithClause)
	if !ok {
		t.Fatalf("expected WithClause, got %T", q.Parts[0].Clauses[1])
	}
}

// ---------------------------------------------------------------------------
// UNION
// ---------------------------------------------------------------------------

func TestUnion(t *testing.T) {
	q := parseQuery(t, `MATCH (n:A) RETURN n UNION MATCH (n:B) RETURN n`)
	if len(q.Parts) != 2 {
		t.Fatalf("expected 2 query parts, got %d", len(q.Parts))
	}
	if len(q.Union) != 1 {
		t.Fatalf("expected 1 UNION, got %d", len(q.Union))
	}
	if q.Union[0].All {
		t.Error("expected UNION, not UNION ALL")
	}
}

func TestUnionAll(t *testing.T) {
	q := parseQuery(t, `MATCH (n:A) RETURN n UNION ALL MATCH (n:B) RETURN n`)
	if !q.Union[0].All {
		t.Error("expected UNION ALL")
	}
}

// ---------------------------------------------------------------------------
// Expressions
// ---------------------------------------------------------------------------

func TestExpression_PropertyAccess(t *testing.T) {
	q := parseQuery(t, `MATCH (n) RETURN n.name`)
	ret := q.Parts[0].Clauses[1].(*ast.ReturnClause)
	_, ok := ret.Items[0].Expr.(*ast.PropertyAccess)
	if !ok {
		t.Errorf("expected PropertyAccess, got %T", ret.Items[0].Expr)
	}
}

func TestExpression_FunctionCall(t *testing.T) {
	q := parseQuery(t, `MATCH (n) RETURN count(n)`)
	ret := q.Parts[0].Clauses[1].(*ast.ReturnClause)
	_, ok := ret.Items[0].Expr.(*ast.FunctionCall)
	if !ok {
		t.Errorf("expected FunctionCall, got %T", ret.Items[0].Expr)
	}
}

func TestExpression_ListLiteral(t *testing.T) {
	q := parseQuery(t, `RETURN [1, 2, 3]`)
	ret := q.Parts[0].Clauses[0].(*ast.ReturnClause)
	_, ok := ret.Items[0].Expr.(*ast.ListLiteral)
	if !ok {
		t.Errorf("expected ListLiteral, got %T", ret.Items[0].Expr)
	}
}

func TestExpression_MapLiteral(t *testing.T) {
	q := parseQuery(t, `RETURN {name: 'Alice', age: 30}`)
	ret := q.Parts[0].Clauses[0].(*ast.ReturnClause)
	_, ok := ret.Items[0].Expr.(*ast.MapLiteral)
	if !ok {
		t.Errorf("expected MapLiteral, got %T", ret.Items[0].Expr)
	}
}

func TestExpression_Parameter(t *testing.T) {
	q := parseQuery(t, `MATCH (n {name: $name}) RETURN n`)
	_ = q // parse only; check no errors
}

func TestExpression_IsNull(t *testing.T) {
	q := parseQuery(t, `MATCH (n) WHERE n.name IS NULL RETURN n`)
	m := q.Parts[0].Clauses[0].(*ast.MatchClause)
	_, ok := m.Where.(*ast.IsNullExpression)
	if !ok {
		t.Errorf("expected IsNullExpression, got %T", m.Where)
	}
}

func TestExpression_IsNotNull(t *testing.T) {
	q := parseQuery(t, `MATCH (n) WHERE n.name IS NOT NULL RETURN n`)
	m := q.Parts[0].Clauses[0].(*ast.MatchClause)
	inn, ok := m.Where.(*ast.IsNullExpression)
	if !ok {
		t.Errorf("expected IsNullExpression, got %T", m.Where)
	}
	if !inn.Not {
		t.Error("expected IS NOT NULL")
	}
}

func TestExpression_CaseSimple(t *testing.T) {
	q := parseQuery(t, `RETURN CASE n.status WHEN 'active' THEN 1 ELSE 0 END`)
	ret := q.Parts[0].Clauses[0].(*ast.ReturnClause)
	ce, ok := ret.Items[0].Expr.(*ast.CaseExpression)
	if !ok {
		t.Errorf("expected CaseExpression, got %T", ret.Items[0].Expr)
	}
	if len(ce.Alternatives) != 1 {
		t.Errorf("expected 1 WHEN clause, got %d", len(ce.Alternatives))
	}
}

func TestExpression_ArithmeticPrecedence(t *testing.T) {
	// 1 + 2 * 3 should parse as 1 + (2 * 3)
	q := parseQuery(t, `RETURN 1 + 2 * 3`)
	ret := q.Parts[0].Clauses[0].(*ast.ReturnClause)
	outer, ok := ret.Items[0].Expr.(*ast.InfixExpression)
	if !ok {
		t.Fatalf("expected InfixExpression, got %T", ret.Items[0].Expr)
	}
	if outer.Operator != "+" {
		t.Errorf("expected outer operator '+', got %q", outer.Operator)
	}
	inner, ok := outer.Right.(*ast.InfixExpression)
	if !ok {
		t.Fatalf("expected inner InfixExpression, got %T", outer.Right)
	}
	if inner.Operator != "*" {
		t.Errorf("expected inner operator '*', got %q", inner.Operator)
	}
}

// ---------------------------------------------------------------------------
// No-error smoke tests for common patterns
// ---------------------------------------------------------------------------

func TestSmoke(t *testing.T) {
	queries := []string{
		`MATCH (n:Person)-[:KNOWS]->(m) RETURN n.name, m.name`,
		`MATCH (n) WHERE n.age > 30 AND n.active = true RETURN n`,
		`CREATE (a:Person {name: 'Alice'})-[:KNOWS]->(b:Person {name: 'Bob'})`,
		`MERGE (n:Person {name: $name}) ON CREATE SET n.created = 1 ON MATCH SET n.updated = 1`,
		`MATCH (n) WITH n ORDER BY n.name SKIP 0 LIMIT 10 RETURN n`,
		`MATCH (a)-[r*..5]->(b) RETURN a, b`,
		`MATCH (n) WHERE n.name STARTS WITH 'A' RETURN n`,
		`MATCH (n) WHERE n.name ENDS WITH 'son' RETURN n`,
		`MATCH (n) WHERE n.name CONTAINS 'lice' RETURN n`,
		`MATCH (n) RETURN n.name, count(*) AS c ORDER BY c DESC`,
		`UNWIND range(1, 10) AS i RETURN i`,
		`MATCH (n) WHERE n.name IN ['Alice', 'Bob'] RETURN n`,
		`MATCH (n) WHERE NOT n.deleted RETURN n`,
		`RETURN [x IN [1,2,3] WHERE x > 1 | x * 2]`,
		`MATCH p = shortestPath((a:Person)-[:KNOWS*]-(b:Person)) RETURN p`,
		`MATCH (n:A) RETURN n UNION ALL MATCH (n:B) RETURN n`,
	}
	for _, q := range queries {
		t.Run(q, func(t *testing.T) {
			l := lexer.New(q)
			p := parser.New(l)
			p.ParseQuery()
			if errs := p.Errors(); len(errs) > 0 {
				t.Errorf("unexpected parse errors: %v", errs)
			}
		})
	}
}

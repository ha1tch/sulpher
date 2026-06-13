// Package ast defines the Abstract Syntax Tree nodes for Cypher.
//
// The node hierarchy mirrors the openCypher 9 grammar:
//
//   - A Query is the root.  It contains one or more SingleQuery clauses,
//     optionally joined by UNION / UNION ALL.
//   - SingleQuery is a sequence of reading, updating, and/or projecting clauses.
//   - Each clause (MATCH, CREATE, MERGE, RETURN, …) is a Statement.
//   - Patterns, expressions, and property maps are Expression subtypes.
package ast

import (
	"fmt"
	"strings"

	"github.com/ha1tch/sulpher/token"
)

// -----------------------------------------------------------------------------
// Core interfaces
// -----------------------------------------------------------------------------

// Node is the root interface for every AST element.
type Node interface {
	TokenLiteral() string
	String() string
}

// Statement represents a clause-level construct (MATCH, CREATE, RETURN, …).
type Statement interface {
	Node
	statementNode()
}

// Expression represents a value-producing construct (literals, operators,
// property access, function calls, pattern predicates, …).
type Expression interface {
	Node
	expressionNode()
}

// -----------------------------------------------------------------------------
// Query root
// -----------------------------------------------------------------------------

// Query is the root AST node produced by parsing a single Cypher input.
// It is either a RegularQuery (one or more SingleQuerys joined by UNION) or a
// StandaloneCall (a bare CALL … YIELD … RETURN).
type Query struct {
	Parts []*SingleQuery // len >= 1
	Union []*UnionPart   // len == len(Parts)-1; empty when no UNION
}

func (q *Query) TokenLiteral() string {
	if len(q.Parts) > 0 {
		return q.Parts[0].TokenLiteral()
	}
	return ""
}

func (q *Query) String() string {
	var sb strings.Builder
	for i, p := range q.Parts {
		if i > 0 {
			sb.WriteString(" ")
			sb.WriteString(q.Union[i-1].String())
			sb.WriteString(" ")
		}
		sb.WriteString(p.String())
	}
	return sb.String()
}

// UnionPart holds the UNION / UNION ALL keyword between two SingleQuery parts.
type UnionPart struct {
	Token token.Token // UNION
	All   bool        // true when UNION ALL
}

func (u *UnionPart) TokenLiteral() string { return u.Token.Literal }
func (u *UnionPart) String() string {
	if u.All {
		return "UNION ALL"
	}
	return "UNION"
}

// SingleQuery is a sequential composition of reading, updating, and/or
// projection clauses that form one arm of a UNION query.
type SingleQuery struct {
	Clauses []Statement
}

func (s *SingleQuery) TokenLiteral() string {
	if len(s.Clauses) > 0 {
		return s.Clauses[0].TokenLiteral()
	}
	return ""
}

func (s *SingleQuery) String() string {
	var parts []string
	for _, c := range s.Clauses {
		parts = append(parts, c.String())
	}
	return strings.Join(parts, "\n")
}

// -----------------------------------------------------------------------------
// Reading clauses
// -----------------------------------------------------------------------------

// MatchClause represents a MATCH (or OPTIONAL MATCH) clause.
type MatchClause struct {
	Token    token.Token  // MATCH
	Optional bool
	Pattern  *Pattern
	Where    Expression // may be nil
}

func (m *MatchClause) statementNode()       {}
func (m *MatchClause) TokenLiteral() string { return m.Token.Literal }
func (m *MatchClause) String() string {
	var sb strings.Builder
	if m.Optional {
		sb.WriteString("OPTIONAL ")
	}
	sb.WriteString("MATCH ")
	sb.WriteString(m.Pattern.String())
	if m.Where != nil {
		sb.WriteString(" WHERE ")
		sb.WriteString(m.Where.String())
	}
	return sb.String()
}

// WithClause represents a WITH clause (acts as a pipeline projection).
type WithClause struct {
	Token      token.Token
	Distinct   bool
	Items      []*ProjectionItem
	OrderBy    []*SortItem
	Skip       Expression
	Limit      Expression
	Where      Expression
}

func (w *WithClause) statementNode()       {}
func (w *WithClause) TokenLiteral() string { return w.Token.Literal }
func (w *WithClause) String() string {
	var sb strings.Builder
	sb.WriteString("WITH ")
	if w.Distinct {
		sb.WriteString("DISTINCT ")
	}
	items := make([]string, len(w.Items))
	for i, it := range w.Items {
		items[i] = it.String()
	}
	sb.WriteString(strings.Join(items, ", "))
	if len(w.OrderBy) > 0 {
		sorts := make([]string, len(w.OrderBy))
		for i, s := range w.OrderBy {
			sorts[i] = s.String()
		}
		sb.WriteString(" ORDER BY ")
		sb.WriteString(strings.Join(sorts, ", "))
	}
	if w.Skip != nil {
		sb.WriteString(" SKIP ")
		sb.WriteString(w.Skip.String())
	}
	if w.Limit != nil {
		sb.WriteString(" LIMIT ")
		sb.WriteString(w.Limit.String())
	}
	if w.Where != nil {
		sb.WriteString(" WHERE ")
		sb.WriteString(w.Where.String())
	}
	return sb.String()
}

// UnwindClause represents UNWIND expr AS var.
type UnwindClause struct {
	Token token.Token
	Expr  Expression
	Alias *Identifier
}

func (u *UnwindClause) statementNode()       {}
func (u *UnwindClause) TokenLiteral() string { return u.Token.Literal }
func (u *UnwindClause) String() string {
	return fmt.Sprintf("UNWIND %s AS %s", u.Expr.String(), u.Alias.String())
}

// -----------------------------------------------------------------------------
// Writing clauses
// -----------------------------------------------------------------------------

// CreateClause represents a CREATE clause.
type CreateClause struct {
	Token   token.Token
	Pattern *Pattern
}

func (c *CreateClause) statementNode()       {}
func (c *CreateClause) TokenLiteral() string { return c.Token.Literal }
func (c *CreateClause) String() string {
	return "CREATE " + c.Pattern.String()
}

// MergeClause represents a MERGE clause with optional ON MATCH / ON CREATE actions.
type MergeClause struct {
	Token        token.Token
	Pattern      *PatternPart // single path pattern (not a full comma list)
	OnMatch      []*SetItem
	OnCreate     []*SetItem
}

func (m *MergeClause) statementNode()       {}
func (m *MergeClause) TokenLiteral() string { return m.Token.Literal }
func (m *MergeClause) String() string {
	var sb strings.Builder
	sb.WriteString("MERGE ")
	sb.WriteString(m.Pattern.String())
	for _, si := range m.OnCreate {
		sb.WriteString(" ON CREATE SET ")
		sb.WriteString(si.String())
	}
	for _, si := range m.OnMatch {
		sb.WriteString(" ON MATCH SET ")
		sb.WriteString(si.String())
	}
	return sb.String()
}

// SetClause represents a SET clause.
type SetClause struct {
	Token token.Token
	Items []*SetItem
}

func (s *SetClause) statementNode()       {}
func (s *SetClause) TokenLiteral() string { return s.Token.Literal }
func (s *SetClause) String() string {
	items := make([]string, len(s.Items))
	for i, it := range s.Items {
		items[i] = it.String()
	}
	return "SET " + strings.Join(items, ", ")
}

// SetItem is one assignment within a SET clause.
// Cypher SET has several forms:
//
//	n.prop = expr        — property assignment
//	n = {map}            — replace all properties
//	n += {map}           — merge properties
//	n:Label              — add label
type SetItem struct {
	Target   Expression // PropertyAccess, NodeRef, or LabelExpression
	Operator string     // "=", "+=", or ":"
	Value    Expression // nil for label-setting
}

func (s *SetItem) String() string {
	if s.Value == nil {
		return s.Target.String()
	}
	return s.Target.String() + " " + s.Operator + " " + s.Value.String()
}

// DeleteClause represents DELETE or DETACH DELETE.
type DeleteClause struct {
	Token  token.Token
	Detach bool
	Exprs  []Expression
}

func (d *DeleteClause) statementNode()       {}
func (d *DeleteClause) TokenLiteral() string { return d.Token.Literal }
func (d *DeleteClause) String() string {
	exprs := make([]string, len(d.Exprs))
	for i, e := range d.Exprs {
		exprs[i] = e.String()
	}
	prefix := "DELETE "
	if d.Detach {
		prefix = "DETACH DELETE "
	}
	return prefix + strings.Join(exprs, ", ")
}

// RemoveClause represents a REMOVE clause (remove properties or labels).
type RemoveClause struct {
	Token token.Token
	Items []*RemoveItem
}

func (r *RemoveClause) statementNode()       {}
func (r *RemoveClause) TokenLiteral() string { return r.Token.Literal }
func (r *RemoveClause) String() string {
	items := make([]string, len(r.Items))
	for i, it := range r.Items {
		items[i] = it.String()
	}
	return "REMOVE " + strings.Join(items, ", ")
}

// RemoveItem is one target within REMOVE.
type RemoveItem struct {
	Target Expression // PropertyAccess or LabelExpression
}

func (ri *RemoveItem) String() string { return ri.Target.String() }

// ForeachClause represents FOREACH (var IN expr | clause…).
type ForeachClause struct {
	Token   token.Token
	Var     *Identifier
	InExpr  Expression
	Clauses []Statement
}

func (f *ForeachClause) statementNode()       {}
func (f *ForeachClause) TokenLiteral() string { return f.Token.Literal }
func (f *ForeachClause) String() string {
	var sb strings.Builder
	sb.WriteString("FOREACH (")
	sb.WriteString(f.Var.String())
	sb.WriteString(" IN ")
	sb.WriteString(f.InExpr.String())
	sb.WriteString(" | ")
	for _, c := range f.Clauses {
		sb.WriteString(c.String())
		sb.WriteString(" ")
	}
	sb.WriteString(")")
	return sb.String()
}

// -----------------------------------------------------------------------------
// Projection clause
// -----------------------------------------------------------------------------

// ReturnClause represents a RETURN clause.
type ReturnClause struct {
	Token    token.Token
	Distinct bool
	Items    []*ProjectionItem
	OrderBy  []*SortItem
	Skip     Expression
	Limit    Expression
}

func (r *ReturnClause) statementNode()       {}
func (r *ReturnClause) TokenLiteral() string { return r.Token.Literal }
func (r *ReturnClause) String() string {
	var sb strings.Builder
	sb.WriteString("RETURN ")
	if r.Distinct {
		sb.WriteString("DISTINCT ")
	}
	items := make([]string, len(r.Items))
	for i, it := range r.Items {
		items[i] = it.String()
	}
	sb.WriteString(strings.Join(items, ", "))
	if len(r.OrderBy) > 0 {
		sorts := make([]string, len(r.OrderBy))
		for i, s := range r.OrderBy {
			sorts[i] = s.String()
		}
		sb.WriteString(" ORDER BY " + strings.Join(sorts, ", "))
	}
	if r.Skip != nil {
		sb.WriteString(" SKIP " + r.Skip.String())
	}
	if r.Limit != nil {
		sb.WriteString(" LIMIT " + r.Limit.String())
	}
	return sb.String()
}

// ProjectionItem is one item in RETURN or WITH.
// Alias is nil when no AS clause is present.
type ProjectionItem struct {
	Expr  Expression
	Alias *Identifier // may be nil
	Star  bool        // true for bare RETURN *
}

func (p *ProjectionItem) TokenLiteral() string { return p.Expr.TokenLiteral() }
func (p *ProjectionItem) String() string {
	if p.Star {
		return "*"
	}
	if p.Alias != nil {
		return p.Expr.String() + " AS " + p.Alias.String()
	}
	return p.Expr.String()
}

// SortItem represents one ORDER BY element.
type SortItem struct {
	Expr       Expression
	Descending bool
}

func (s *SortItem) String() string {
	if s.Descending {
		return s.Expr.String() + " DESC"
	}
	return s.Expr.String() + " ASC"
}

// -----------------------------------------------------------------------------
// Procedure call clause
// -----------------------------------------------------------------------------

// CallClause represents a CALL procedureName(args) YIELD … clause.
type CallClause struct {
	Token      token.Token
	ProcedureName *QualifiedName
	Args       []Expression
	Yield      []*YieldItem // nil means no YIELD
	Where      Expression   // CALL … YIELD … WHERE …  (openCypher extension)
}

func (c *CallClause) statementNode()       {}
func (c *CallClause) TokenLiteral() string { return c.Token.Literal }
func (c *CallClause) String() string {
	var sb strings.Builder
	sb.WriteString("CALL ")
	sb.WriteString(c.ProcedureName.String())
	sb.WriteString("(")
	args := make([]string, len(c.Args))
	for i, a := range c.Args {
		args[i] = a.String()
	}
	sb.WriteString(strings.Join(args, ", "))
	sb.WriteString(")")
	if len(c.Yield) > 0 {
		yields := make([]string, len(c.Yield))
		for i, y := range c.Yield {
			yields[i] = y.String()
		}
		sb.WriteString(" YIELD " + strings.Join(yields, ", "))
	}
	if c.Where != nil {
		sb.WriteString(" WHERE " + c.Where.String())
	}
	return sb.String()
}

// YieldItem is one item in a YIELD clause.
type YieldItem struct {
	Name  *Identifier
	Alias *Identifier // may be nil
}

func (y *YieldItem) String() string {
	if y.Alias != nil {
		return y.Name.String() + " AS " + y.Alias.String()
	}
	return y.Name.String()
}

// QualifiedName represents a dotted procedure/function name, e.g. apoc.util.sleep.
type QualifiedName struct {
	Parts []*Identifier
}

func (q *QualifiedName) expressionNode()      {}
func (q *QualifiedName) TokenLiteral() string {
	if len(q.Parts) > 0 {
		return q.Parts[0].TokenLiteral()
	}
	return ""
}
func (q *QualifiedName) String() string {
	parts := make([]string, len(q.Parts))
	for i, p := range q.Parts {
		parts[i] = p.Value
	}
	return strings.Join(parts, ".")
}

// -----------------------------------------------------------------------------
// Graph patterns
// -----------------------------------------------------------------------------

// Pattern is a comma-separated list of PatternParts in a MATCH or CREATE clause.
type Pattern struct {
	Parts []*PatternPart
}

func (p *Pattern) TokenLiteral() string {
	if len(p.Parts) > 0 {
		return p.Parts[0].TokenLiteral()
	}
	return ""
}
func (p *Pattern) String() string {
	parts := make([]string, len(p.Parts))
	for i, pt := range p.Parts {
		parts[i] = pt.String()
	}
	return strings.Join(parts, ", ")
}

// PatternPart is one path pattern, optionally bound to a variable.
// e.g.  p = (a)-[:KNOWS]->(b)
type PatternPart struct {
	Variable *Identifier // may be nil
	All      bool        // true when produced by allShortestPaths(…)
	Elements []PatternElement
}

func (p *PatternPart) TokenLiteral() string {
	if len(p.Elements) > 0 {
		return p.Elements[0].TokenLiteral()
	}
	return ""
}
func (p *PatternPart) String() string {
	var sb strings.Builder
	if p.Variable != nil {
		sb.WriteString(p.Variable.String())
		sb.WriteString(" = ")
	}
	if p.All {
		sb.WriteString("allShortestPaths(")
	}
	for _, e := range p.Elements {
		sb.WriteString(e.String())
	}
	if p.All {
		sb.WriteString(")")
	}
	return sb.String()
}

// PatternElement is either a NodePattern or a RelationshipPattern.
type PatternElement interface {
	Node
	patternElementNode()
}

// NodePattern represents a node in a pattern: (var:Label {props}).
type NodePattern struct {
	Token       token.Token
	Variable    *Identifier   // may be nil
	Labels      []*Identifier // may be empty; used for simple :Label:Label form
	LabelFilter LabelFilter   // may be nil; used for boolean :A&B|!C form (Neo4j 5+)
	Properties  Expression    // MapLiteral or Parameter; may be nil
	InlineWhere Expression    // may be nil; inline WHERE predicate: (n WHERE n.age > 18)
}

func (n *NodePattern) patternElementNode()     {}
func (n *NodePattern) TokenLiteral() string    { return n.Token.Literal }
func (n *NodePattern) String() string {
	var sb strings.Builder
	sb.WriteString("(")
	if n.Variable != nil {
		sb.WriteString(n.Variable.String())
	}
	for _, l := range n.Labels {
		sb.WriteString(":")
		sb.WriteString(l.String())
	}
	if n.Properties != nil {
		sb.WriteString(" ")
		sb.WriteString(n.Properties.String())
	}
	if n.InlineWhere != nil {
		sb.WriteString(" WHERE ")
		sb.WriteString(n.InlineWhere.String())
	}
	sb.WriteString(")")
	return sb.String()
}

// RelationshipPattern represents a relationship in a pattern.
// Direction:
//
//	Left  true,  Right false → <-[…]-
//	Left  false, Right true  → -[…]->
//	Left  false, Right false → -[…]-  (undirected)
type RelationshipPattern struct {
	Token       token.Token
	Left        bool            // arrow on left side
	Right       bool            // arrow on right side
	Variable    *Identifier     // may be nil
	RelTypes    []*Identifier   // may be empty; alternatives separated by | (simple form)
	LabelFilter LabelFilter     // may be nil; boolean type expression (Neo4j 5+)
	RangeMin    *IntegerLiteral // may be nil (unbounded)
	RangeMax    *IntegerLiteral // may be nil (unbounded)
	HasRange    bool            // true when [*] or [*n..m] is present
	QuantMin    *IntegerLiteral // may be nil; quantified path {n,m} min (Neo4j 25+)
	QuantMax    *IntegerLiteral // may be nil; quantified path {n,m} max
	HasQuant    bool            // true when {n,m} quantifier is present
	Properties  Expression      // MapLiteral or Parameter; may be nil
}

func (r *RelationshipPattern) patternElementNode()   {}
func (r *RelationshipPattern) TokenLiteral() string  { return r.Token.Literal }
func (r *RelationshipPattern) String() string {
	var sb strings.Builder
	if r.Left {
		sb.WriteString("<")
	}
	sb.WriteString("-")
	sb.WriteString("[")
	if r.Variable != nil {
		sb.WriteString(r.Variable.String())
	}
	for i, rt := range r.RelTypes {
		if i > 0 {
			sb.WriteString("|")
		} else {
			sb.WriteString(":")
		}
		sb.WriteString(rt.String())
	}
	if r.HasRange {
		sb.WriteString("*")
		if r.RangeMin != nil {
			sb.WriteString(r.RangeMin.String())
		}
		if r.RangeMin != nil || r.RangeMax != nil {
			sb.WriteString("..")
		}
		if r.RangeMax != nil {
			sb.WriteString(r.RangeMax.String())
		}
	}
	if r.Properties != nil {
		sb.WriteString(" ")
		sb.WriteString(r.Properties.String())
	}
	sb.WriteString("]")
	sb.WriteString("-")
	if r.Right {
		sb.WriteString(">")
	}
	return sb.String()
}

// -----------------------------------------------------------------------------
// Identifiers and literals
// -----------------------------------------------------------------------------

// Identifier represents a simple name (variable, label, property key, …).
type Identifier struct {
	Token    token.Token
	Value    string
	Backtick bool // true when the source used backtick escaping
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
func (i *Identifier) String() string {
	if i.Backtick {
		return "`" + i.Value + "`"
	}
	return i.Value
}

// IntegerLiteral represents an integer literal.
type IntegerLiteral struct {
	Token token.Token
	Value int64
}

func (il *IntegerLiteral) expressionNode()      {}
func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }
func (il *IntegerLiteral) String() string       { return il.Token.Literal }

// FloatLiteral represents a floating-point literal.
type FloatLiteral struct {
	Token token.Token
	Value float64
}

func (fl *FloatLiteral) expressionNode()      {}
func (fl *FloatLiteral) TokenLiteral() string { return fl.Token.Literal }
func (fl *FloatLiteral) String() string       { return fl.Token.Literal }

// StringLiteral represents a string literal ('…' or "…").
type StringLiteral struct {
	Token token.Token
	Value string // unescaped value
}

func (sl *StringLiteral) expressionNode()      {}
func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }
func (sl *StringLiteral) String() string {
	return "'" + sl.Value + "'"
}

// BooleanLiteral represents true or false.
type BooleanLiteral struct {
	Token token.Token
	Value bool
}

func (bl *BooleanLiteral) expressionNode()      {}
func (bl *BooleanLiteral) TokenLiteral() string { return bl.Token.Literal }
func (bl *BooleanLiteral) String() string {
	if bl.Value {
		return "true"
	}
	return "false"
}

// NullLiteral represents the null literal.
type NullLiteral struct {
	Token token.Token
}

func (nl *NullLiteral) expressionNode()      {}
func (nl *NullLiteral) TokenLiteral() string { return nl.Token.Literal }
func (nl *NullLiteral) String() string       { return "null" }

// Parameter represents a query parameter ($name or {name}).
type Parameter struct {
	Token token.Token
	Name  string
}

func (p *Parameter) expressionNode()      {}
func (p *Parameter) TokenLiteral() string { return p.Token.Literal }
func (p *Parameter) String() string       { return "$" + p.Name }

// MapLiteral represents a property map literal: {key: val, …}.
type MapLiteral struct {
	Token  token.Token
	Pairs  []*MapPair
}

func (m *MapLiteral) expressionNode()      {}
func (m *MapLiteral) TokenLiteral() string { return m.Token.Literal }
func (m *MapLiteral) String() string {
	pairs := make([]string, len(m.Pairs))
	for i, p := range m.Pairs {
		pairs[i] = p.Key.String() + ": " + p.Value.String()
	}
	return "{" + strings.Join(pairs, ", ") + "}"
}

// MapPair is one key–value entry in a MapLiteral.
type MapPair struct {
	Key   *Identifier
	Value Expression
}

// ListLiteral represents a list literal: [expr, expr, …].
type ListLiteral struct {
	Token    token.Token
	Elements []Expression
}

func (l *ListLiteral) expressionNode()      {}
func (l *ListLiteral) TokenLiteral() string { return l.Token.Literal }
func (l *ListLiteral) String() string {
	elems := make([]string, len(l.Elements))
	for i, e := range l.Elements {
		elems[i] = e.String()
	}
	return "[" + strings.Join(elems, ", ") + "]"
}

// -----------------------------------------------------------------------------
// Expressions
// -----------------------------------------------------------------------------

// InfixExpression represents a binary infix operation (a + b, a AND b, …).
type InfixExpression struct {
	Token    token.Token
	Left     Expression
	Operator string
	Right    Expression
}

func (ie *InfixExpression) expressionNode()      {}
func (ie *InfixExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *InfixExpression) String() string {
	return "(" + ie.Left.String() + " " + ie.Operator + " " + ie.Right.String() + ")"
}

// PrefixExpression represents a unary prefix operation (NOT x, -x, …).
type PrefixExpression struct {
	Token    token.Token
	Operator string
	Right    Expression
}

func (pe *PrefixExpression) expressionNode()      {}
func (pe *PrefixExpression) TokenLiteral() string { return pe.Token.Literal }
func (pe *PrefixExpression) String() string {
	return "(" + pe.Operator + pe.Right.String() + ")"
}

// PropertyAccess represents node.property or relationship.property.
type PropertyAccess struct {
	Token    token.Token
	Object   Expression
	Property *Identifier
}

func (pa *PropertyAccess) expressionNode()      {}
func (pa *PropertyAccess) TokenLiteral() string { return pa.Token.Literal }
func (pa *PropertyAccess) String() string {
	return pa.Object.String() + "." + pa.Property.String()
}

// DynamicPropertyAccess represents expr[keyExpr].
type DynamicPropertyAccess struct {
	Token  token.Token
	Object Expression
	Key    Expression
}

func (d *DynamicPropertyAccess) expressionNode()      {}
func (d *DynamicPropertyAccess) TokenLiteral() string { return d.Token.Literal }
func (d *DynamicPropertyAccess) String() string {
	return d.Object.String() + "[" + d.Key.String() + "]"
}

// ListSlice represents list[from..to] (either bound may be nil for open ranges).
type ListSlice struct {
	Token token.Token
	List  Expression
	From  Expression // may be nil
	To    Expression // may be nil
}

func (ls *ListSlice) expressionNode()      {}
func (ls *ListSlice) TokenLiteral() string { return ls.Token.Literal }
func (ls *ListSlice) String() string {
	from := ""
	if ls.From != nil {
		from = ls.From.String()
	}
	to := ""
	if ls.To != nil {
		to = ls.To.String()
	}
	return ls.List.String() + "[" + from + ".." + to + "]"
}

// FunctionCall represents a function invocation: name(args…) or name(DISTINCT arg).
type FunctionCall struct {
	Token     token.Token
	Name      *QualifiedName
	Distinct  bool
	Arguments []Expression
}

func (fc *FunctionCall) expressionNode()      {}
func (fc *FunctionCall) TokenLiteral() string { return fc.Token.Literal }
func (fc *FunctionCall) String() string {
	args := make([]string, len(fc.Arguments))
	for i, a := range fc.Arguments {
		args[i] = a.String()
	}
	prefix := ""
	if fc.Distinct {
		prefix = "DISTINCT "
	}
	return fc.Name.String() + "(" + prefix + strings.Join(args, ", ") + ")"
}

// CaseExpression represents a CASE expression (simple or generic).
type CaseExpression struct {
	Token       token.Token
	Operand     Expression   // nil for searched CASE
	Alternatives []*CaseWhen
	Default      Expression  // nil when no ELSE clause
}

func (c *CaseExpression) expressionNode()      {}
func (c *CaseExpression) TokenLiteral() string { return c.Token.Literal }
func (c *CaseExpression) String() string {
	var sb strings.Builder
	sb.WriteString("CASE")
	if c.Operand != nil {
		sb.WriteString(" " + c.Operand.String())
	}
	for _, alt := range c.Alternatives {
		sb.WriteString(" WHEN " + alt.When.String() + " THEN " + alt.Then.String())
	}
	if c.Default != nil {
		sb.WriteString(" ELSE " + c.Default.String())
	}
	sb.WriteString(" END")
	return sb.String()
}

// CaseWhen is one WHEN … THEN … branch.
type CaseWhen struct {
	When Expression
	Then Expression
}

// ListComprehension represents [var IN expr WHERE pred | mapExpr].
type ListComprehension struct {
	Token     token.Token
	Variable  *Identifier
	InExpr    Expression
	Where     Expression  // may be nil
	MapExpr   Expression  // may be nil (bare [x IN list] returns filtered list)
}

func (lc *ListComprehension) expressionNode()      {}
func (lc *ListComprehension) TokenLiteral() string { return lc.Token.Literal }
func (lc *ListComprehension) String() string {
	var sb strings.Builder
	sb.WriteString("[")
	sb.WriteString(lc.Variable.String())
	sb.WriteString(" IN ")
	sb.WriteString(lc.InExpr.String())
	if lc.Where != nil {
		sb.WriteString(" WHERE ")
		sb.WriteString(lc.Where.String())
	}
	if lc.MapExpr != nil {
		sb.WriteString(" | ")
		sb.WriteString(lc.MapExpr.String())
	}
	sb.WriteString("]")
	return sb.String()
}

// PatternComprehension represents [(var)-[r]->(n) WHERE pred | expr].
type PatternComprehension struct {
	Token   token.Token
	Pattern *PatternPart
	Where   Expression // may be nil
	MapExpr Expression
}

func (pc *PatternComprehension) expressionNode()      {}
func (pc *PatternComprehension) TokenLiteral() string { return pc.Token.Literal }
func (pc *PatternComprehension) String() string {
	var sb strings.Builder
	sb.WriteString("[")
	sb.WriteString(pc.Pattern.String())
	if pc.Where != nil {
		sb.WriteString(" WHERE ")
		sb.WriteString(pc.Where.String())
	}
	sb.WriteString(" | ")
	sb.WriteString(pc.MapExpr.String())
	sb.WriteString("]")
	return sb.String()
}

// QuantifierExpression represents ALL/ANY/NONE/SINGLE/FILTER(var IN expr WHERE pred).
type QuantifierExpression struct {
	Token     token.Token
	Quantifier string // "ALL", "ANY", "NONE", "SINGLE", "FILTER"
	Variable  *Identifier
	InExpr    Expression
	Where     Expression
}

func (q *QuantifierExpression) expressionNode()      {}
func (q *QuantifierExpression) TokenLiteral() string { return q.Token.Literal }
func (q *QuantifierExpression) String() string {
	var sb strings.Builder
	sb.WriteString(q.Quantifier)
	sb.WriteString("(")
	sb.WriteString(q.Variable.String())
	sb.WriteString(" IN ")
	sb.WriteString(q.InExpr.String())
	if q.Where != nil {
		sb.WriteString(" WHERE ")
		sb.WriteString(q.Where.String())
	}
	sb.WriteString(")")
	return sb.String()
}

// ExistsSubquery represents EXISTS { matchPattern [WHERE pred] }.
type ExistsSubquery struct {
	Token  token.Token
	Query  *Query
}

func (e *ExistsSubquery) expressionNode()      {}
func (e *ExistsSubquery) TokenLiteral() string { return e.Token.Literal }
func (e *ExistsSubquery) String() string {
	return "EXISTS { " + e.Query.String() + " }"
}

// LabelExpression represents n:Label or n:Label1|Label2 (used in WHERE and SET).
type LabelExpression struct {
	Token  token.Token
	Target Expression
	Labels []*Identifier
}

func (l *LabelExpression) expressionNode()      {}
func (l *LabelExpression) TokenLiteral() string { return l.Token.Literal }
func (l *LabelExpression) String() string {
	labels := make([]string, len(l.Labels))
	for i, lbl := range l.Labels {
		labels[i] = ":" + lbl.String()
	}
	return l.Target.String() + strings.Join(labels, "")
}

// LabelFilterExpression represents a label boolean expression used in Neo4j 5+
// node and relationship patterns: (n:A&B), (n:A|B), (n:!A), (n:%).
//
// The grammar has three forms:
//   LabelOr  = LabelAnd  ("|" LabelAnd)*
//   LabelAnd = LabelNot  ("&" LabelNot)*
//   LabelNot = "!" LabelNot | LabelAtom
//   LabelAtom = LabelName | "%" | "(" LabelOr ")"
//
// The miniparser in parser/label.go produces this tree directly.
type LabelFilterOr struct {
	Token token.Token
	Left  LabelFilter
	Right LabelFilter // nil when there is only one term
}

func (l *LabelFilterOr) labelFilterNode()     {}
func (l *LabelFilterOr) TokenLiteral() string { return l.Token.Literal }
func (l *LabelFilterOr) String() string {
	if l.Right == nil {
		return l.Left.String()
	}
	return l.Left.String() + "|" + l.Right.String()
}

type LabelFilterAnd struct {
	Token token.Token
	Left  LabelFilter
	Right LabelFilter
}

func (l *LabelFilterAnd) labelFilterNode()     {}
func (l *LabelFilterAnd) TokenLiteral() string { return l.Token.Literal }
func (l *LabelFilterAnd) String() string {
	return l.Left.String() + "&" + l.Right.String()
}

type LabelFilterNot struct {
	Token  token.Token
	Inner  LabelFilter
}

func (l *LabelFilterNot) labelFilterNode()     {}
func (l *LabelFilterNot) TokenLiteral() string { return l.Token.Literal }
func (l *LabelFilterNot) String() string       { return "!" + l.Inner.String() }

type LabelFilterName struct {
	Token token.Token
	Value string
}

func (l *LabelFilterName) labelFilterNode()     {}
func (l *LabelFilterName) TokenLiteral() string { return l.Token.Literal }
func (l *LabelFilterName) String() string       { return l.Value }

type LabelFilterWildcard struct {
	Token token.Token
}

func (l *LabelFilterWildcard) labelFilterNode()     {}
func (l *LabelFilterWildcard) TokenLiteral() string { return l.Token.Literal }
func (l *LabelFilterWildcard) String() string       { return "%" }

// LabelFilter is the interface implemented by all label boolean expression nodes.
type LabelFilter interface {
	Node
	labelFilterNode()
}

// ShortestPathExpression wraps a pattern in shortestPath(…) or allShortestPaths(…).
type ShortestPathExpression struct {
	Token   token.Token
	All     bool // true for allShortestPaths
	Pattern *PatternPart
}

func (sp *ShortestPathExpression) expressionNode()      {}
func (sp *ShortestPathExpression) TokenLiteral() string { return sp.Token.Literal }
func (sp *ShortestPathExpression) String() string {
	fn := "shortestPath"
	if sp.All {
		fn = "allShortestPaths"
	}
	return fn + "(" + sp.Pattern.String() + ")"
}

// CountStar represents the COUNT(*) aggregate form.
type CountStar struct {
	Token token.Token
}

func (cs *CountStar) expressionNode()      {}
func (cs *CountStar) TokenLiteral() string { return cs.Token.Literal }
func (cs *CountStar) String() string       { return "count(*)" }

// InExpression represents expr IN listExpr.
type InExpression struct {
	Token token.Token
	Left  Expression
	Right Expression
	Not   bool
}

func (ie *InExpression) expressionNode()      {}
func (ie *InExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *InExpression) String() string {
	op := " IN "
	if ie.Not {
		op = " NOT IN "
	}
	return ie.Left.String() + op + ie.Right.String()
}

// IsNullExpression represents expr IS NULL or expr IS NOT NULL.
type IsNullExpression struct {
	Token token.Token
	Expr  Expression
	Not   bool
}

func (in *IsNullExpression) expressionNode()      {}
func (in *IsNullExpression) TokenLiteral() string { return in.Token.Literal }
func (in *IsNullExpression) String() string {
	if in.Not {
		return in.Expr.String() + " IS NOT NULL"
	}
	return in.Expr.String() + " IS NULL"
}

// StringPredicate represents STARTS WITH, ENDS WITH, CONTAINS, or =~ (regex).
type StringPredicate struct {
	Token     token.Token
	Left      Expression
	Predicate string // "STARTS WITH", "ENDS WITH", "CONTAINS", "=~"
	Right     Expression
	Not       bool
}

func (sp *StringPredicate) expressionNode()      {}
func (sp *StringPredicate) TokenLiteral() string { return sp.Token.Literal }
func (sp *StringPredicate) String() string {
	prefix := ""
	if sp.Not {
		prefix = "NOT "
	}
	return sp.Left.String() + " " + prefix + sp.Predicate + " " + sp.Right.String()
}

// -----------------------------------------------------------------------------
// Subquery clause (Neo4j 5+)
// -----------------------------------------------------------------------------

// CallSubquery represents a CALL { … } subquery clause (Neo4j 5+).
// This is distinct from a CALL procedureName(…) procedure invocation.
//
// Forms:
//
//	CALL (var1, var2) { query }                           — explicit scope clause
//	CALL { query }                                        — implicit (deprecated in 5.x)
//	CALL (var1) { query } IN TRANSACTIONS [OF n ROWS]     — batched form
//	CALL (var1) { query } IN n CONCURRENT TRANSACTIONS   — concurrent form
type CallSubquery struct {
	Token         token.Token   // CALL
	ImportVars    []*Identifier // variables in the scope clause (var1, var2); may be empty
	Body          *SingleQuery
	InTransactions bool
	BatchSize      Expression // may be nil
	Concurrent     bool
}

func (c *CallSubquery) statementNode()       {}
func (c *CallSubquery) TokenLiteral() string { return c.Token.Literal }
func (c *CallSubquery) String() string {
	s := "CALL"
	if len(c.ImportVars) > 0 {
		parts := make([]string, len(c.ImportVars))
		for i, v := range c.ImportVars {
			parts[i] = v.Value
		}
		s += " (" + strings.Join(parts, ", ") + ")"
	}
	s += " { " + c.Body.String() + " }"
	if c.InTransactions {
		s += " IN TRANSACTIONS"
		if c.BatchSize != nil {
			s += " OF " + c.BatchSize.String() + " ROWS"
		}
	}
	return s
}

// -----------------------------------------------------------------------------
// Subquery expressions (Neo4j 5+) and reduce() (openCypher 9)
// -----------------------------------------------------------------------------

// CountSubquery represents COUNT { … } — a subquery expression that returns
// the number of rows the inner query produces. Distinct from count() aggregate.
//
//	MATCH (n) WHERE COUNT { (n)-[:KNOWS]->(m) } > 3 RETURN n
type CountSubquery struct {
	Token token.Token
	Body  *SingleQuery
}

func (c *CountSubquery) expressionNode()      {}
func (c *CountSubquery) TokenLiteral() string { return c.Token.Literal }
func (c *CountSubquery) String() string       { return "COUNT { " + c.Body.String() + " }" }

// CollectSubquery represents COLLECT { … } — a subquery expression that
// returns a list of values from the RETURN clause of the inner query.
//
//	MATCH (n) SET n.friends = COLLECT { MATCH (n)-[:KNOWS]->(m) RETURN m.name }
type CollectSubquery struct {
	Token token.Token
	Body  *SingleQuery
}

func (c *CollectSubquery) expressionNode()      {}
func (c *CollectSubquery) TokenLiteral() string { return c.Token.Literal }
func (c *CollectSubquery) String() string       { return "COLLECT { " + c.Body.String() + " }" }

// ReduceExpression represents reduce(acc = seed, x IN list | expr).
// The accumulator variable and seed value are initialised once; the map
// expression is evaluated for each element and accumulated.
type ReduceExpression struct {
	Token       token.Token
	Accumulator *Identifier
	Seed        Expression
	Variable    *Identifier
	InExpr      Expression
	MapExpr     Expression
}

func (r *ReduceExpression) expressionNode()      {}
func (r *ReduceExpression) TokenLiteral() string { return r.Token.Literal }
func (r *ReduceExpression) String() string {
	return "reduce(" +
		r.Accumulator.String() + " = " + r.Seed.String() +
		", " + r.Variable.String() +
		" IN " + r.InExpr.String() +
		" | " + r.MapExpr.String() + ")"
}

// LoadCSVClause represents a LOAD CSV [WITH HEADERS] FROM expr AS var clause.
type LoadCSVClause struct {
	Token       token.Token
	WithHeaders bool
	URL         Expression
	Alias       *Identifier
	FieldTerminator Expression // optional FIELDTERMINATOR expr
}

func (l *LoadCSVClause) statementNode()       {}
func (l *LoadCSVClause) TokenLiteral() string { return l.Token.Literal }
func (l *LoadCSVClause) String() string {
	s := "LOAD CSV"
	if l.WithHeaders {
		s += " WITH HEADERS"
	}
	s += " FROM " + l.URL.String() + " AS " + l.Alias.String()
	if l.FieldTerminator != nil {
		s += " FIELDTERMINATOR " + l.FieldTerminator.String()
	}
	return s
}

// FinishClause represents the FINISH clause (Cypher 25).
// Terminates a query without returning any rows.
type FinishClause struct {
	Token token.Token
}

func (f *FinishClause) statementNode()       {}
func (f *FinishClause) TokenLiteral() string { return f.Token.Literal }
func (f *FinishClause) String() string       { return "FINISH" }

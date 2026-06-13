// Package sulpher provides a parser for the Cypher graph query language.
//
// Cypher is a declarative, SQL-inspired graph query language developed by
// Neo4j and standardised through the openCypher project. This package parses
// Cypher queries into an Abstract Syntax Tree (AST) that can be analysed,
// transformed, or executed in Go.
//
// Example usage:
//
//	query, errors := sulpher.Parse(`MATCH (n:Person)-[:KNOWS]->(m) RETURN n.name`)
//	if len(errors) > 0 {
//	    for _, err := range errors {
//	        fmt.Println("Error:", err)
//	    }
//	    return
//	}
//	fmt.Println(query.String())
package sulpher

import (
	"github.com/ha1tch/sulpher/ast"
	"github.com/ha1tch/sulpher/lexer"
	"github.com/ha1tch/sulpher/parser"
	"github.com/ha1tch/sulpher/token"
)

// Parse parses a Cypher query string and returns the AST root and any errors.
// The returned slice is empty when parsing succeeds without errors.
func Parse(input string) (*ast.Query, []string) {
	l := lexer.New(input)
	p := parser.New(l)
	query := p.ParseQuery()
	return query, p.Errors()
}

// Tokenize returns all tokens produced by scanning the input, including EOF.
func Tokenize(input string) []token.Token {
	return lexer.Tokenize(input)
}

// -----------------------------------------------------------------------------
// Re-exported types — convenience aliases matching the tsqlparser pattern
// -----------------------------------------------------------------------------

// Root types
type (
	Query       = ast.Query
	SingleQuery = ast.SingleQuery
	UnionPart   = ast.UnionPart
)

// Clause types
type (
	MatchClause   = ast.MatchClause
	WithClause    = ast.WithClause
	UnwindClause  = ast.UnwindClause
	CreateClause  = ast.CreateClause
	MergeClause   = ast.MergeClause
	SetClause     = ast.SetClause
	DeleteClause  = ast.DeleteClause
	RemoveClause  = ast.RemoveClause
	ForeachClause = ast.ForeachClause
	ReturnClause  = ast.ReturnClause
	CallClause    = ast.CallClause
)

// Pattern types
type (
	Pattern             = ast.Pattern
	PatternPart         = ast.PatternPart
	NodePattern         = ast.NodePattern
	RelationshipPattern = ast.RelationshipPattern
)

// Projection types
type (
	ProjectionItem = ast.ProjectionItem
	SortItem       = ast.SortItem
	YieldItem      = ast.YieldItem
	SetItem        = ast.SetItem
	RemoveItem     = ast.RemoveItem
)

// Expression types
type (
	Identifier               = ast.Identifier
	QualifiedName            = ast.QualifiedName
	IntegerLiteral           = ast.IntegerLiteral
	FloatLiteral             = ast.FloatLiteral
	StringLiteral            = ast.StringLiteral
	BooleanLiteral           = ast.BooleanLiteral
	NullLiteral              = ast.NullLiteral
	Parameter                = ast.Parameter
	MapLiteral               = ast.MapLiteral
	MapPair                  = ast.MapPair
	ListLiteral              = ast.ListLiteral
	InfixExpression          = ast.InfixExpression
	PrefixExpression         = ast.PrefixExpression
	PropertyAccess           = ast.PropertyAccess
	DynamicPropertyAccess    = ast.DynamicPropertyAccess
	ListSlice                = ast.ListSlice
	FunctionCall             = ast.FunctionCall
	CaseExpression           = ast.CaseExpression
	CaseWhen                 = ast.CaseWhen
	ListComprehension        = ast.ListComprehension
	PatternComprehension     = ast.PatternComprehension
	QuantifierExpression     = ast.QuantifierExpression
	ExistsSubquery           = ast.ExistsSubquery
	LabelExpression          = ast.LabelExpression
	ShortestPathExpression   = ast.ShortestPathExpression
	CountStar                = ast.CountStar
	InExpression             = ast.InExpression
	IsNullExpression         = ast.IsNullExpression
	StringPredicate          = ast.StringPredicate
)

// Token type
type Token = token.Token

// Statement and Expression base interfaces
type (
	Statement  = ast.Statement
	Expression = ast.Expression
	Node       = ast.Node
)

// -----------------------------------------------------------------------------
// Visitor infrastructure
// -----------------------------------------------------------------------------

// Visitor defines an interface for depth-first AST traversal.
type Visitor interface {
	Visit(node ast.Node) Visitor
}

// Walk traverses the AST rooted at node in depth-first order, calling
// v.Visit on each node. If Visit returns nil the subtree is not descended.
func Walk(v Visitor, node ast.Node) {
	if v = v.Visit(node); v == nil {
		return
	}

	switch n := node.(type) {
	case *ast.Query:
		for _, part := range n.Parts {
			Walk(v, part)
		}
	case *ast.SingleQuery:
		for _, clause := range n.Clauses {
			Walk(v, clause)
		}
	case *ast.MatchClause:
		Walk(v, n.Pattern)
		if n.Where != nil {
			Walk(v, n.Where)
		}
	case *ast.WithClause:
		for _, item := range n.Items {
			Walk(v, item.Expr)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}
	case *ast.UnwindClause:
		Walk(v, n.Expr)
	case *ast.CreateClause:
		Walk(v, n.Pattern)
	case *ast.MergeClause:
		Walk(v, n.Pattern)
	case *ast.SetClause:
		for _, item := range n.Items {
			if item.Value != nil {
				Walk(v, item.Value)
			}
		}
	case *ast.DeleteClause:
		for _, e := range n.Exprs {
			Walk(v, e)
		}
	case *ast.RemoveClause:
		for _, item := range n.Items {
			Walk(v, item.Target)
		}
	case *ast.ReturnClause:
		for _, item := range n.Items {
			Walk(v, item.Expr)
		}
		for _, s := range n.OrderBy {
			Walk(v, s.Expr)
		}
	case *ast.CallClause:
		for _, arg := range n.Args {
			Walk(v, arg)
		}
	case *ast.Pattern:
		for _, part := range n.Parts {
			Walk(v, part)
		}
	case *ast.PatternPart:
		for _, elem := range n.Elements {
			Walk(v, elem)
		}
	case *ast.NodePattern:
		if n.Properties != nil {
			Walk(v, n.Properties)
		}
	case *ast.RelationshipPattern:
		if n.Properties != nil {
			Walk(v, n.Properties)
		}
	case *ast.InfixExpression:
		Walk(v, n.Left)
		Walk(v, n.Right)
	case *ast.PrefixExpression:
		Walk(v, n.Right)
	case *ast.PropertyAccess:
		Walk(v, n.Object)
	case *ast.DynamicPropertyAccess:
		Walk(v, n.Object)
		Walk(v, n.Key)
	case *ast.FunctionCall:
		for _, arg := range n.Arguments {
			Walk(v, arg)
		}
	case *ast.CaseExpression:
		if n.Operand != nil {
			Walk(v, n.Operand)
		}
		for _, alt := range n.Alternatives {
			Walk(v, alt.When)
			Walk(v, alt.Then)
		}
		if n.Default != nil {
			Walk(v, n.Default)
		}
	case *ast.ListLiteral:
		for _, e := range n.Elements {
			Walk(v, e)
		}
	case *ast.MapLiteral:
		for _, pair := range n.Pairs {
			Walk(v, pair.Value)
		}
	case *ast.ListComprehension:
		Walk(v, n.InExpr)
		if n.Where != nil {
			Walk(v, n.Where)
		}
		if n.MapExpr != nil {
			Walk(v, n.MapExpr)
		}
	case *ast.QuantifierExpression:
		Walk(v, n.InExpr)
		if n.Where != nil {
			Walk(v, n.Where)
		}
	case *ast.ExistsSubquery:
		Walk(v, n.Query)

	case *ast.StringPredicate:
		Walk(v, n.Left)
		Walk(v, n.Right)

	case *ast.InExpression:
		Walk(v, n.Left)
		Walk(v, n.Right)

	case *ast.IsNullExpression:
		Walk(v, n.Expr)

	case *ast.ShortestPathExpression:
		Walk(v, n.Pattern)
	}
}

// -----------------------------------------------------------------------------
// Inspector
// -----------------------------------------------------------------------------

// Inspector collects all AST nodes for convenient querying.
type Inspector struct {
	nodes []ast.Node
}

// NewInspector creates a new Inspector for the given query AST.
func NewInspector(query *ast.Query) *Inspector {
	insp := &Inspector{}
	Walk(collectVisitor{insp}, query)
	return insp
}

type collectVisitor struct{ insp *Inspector }

func (cv collectVisitor) Visit(node ast.Node) Visitor {
	if node != nil {
		cv.insp.nodes = append(cv.insp.nodes, node)
	}
	return cv
}

// FindMatchClauses returns all MATCH clauses in the AST.
func (insp *Inspector) FindMatchClauses() []*ast.MatchClause {
	var out []*ast.MatchClause
	for _, n := range insp.nodes {
		if m, ok := n.(*ast.MatchClause); ok {
			out = append(out, m)
		}
	}
	return out
}

// FindReturnClauses returns all RETURN clauses in the AST.
func (insp *Inspector) FindReturnClauses() []*ast.ReturnClause {
	var out []*ast.ReturnClause
	for _, n := range insp.nodes {
		if r, ok := n.(*ast.ReturnClause); ok {
			out = append(out, r)
		}
	}
	return out
}

// FindFunctionCalls returns all function call expressions in the AST.
func (insp *Inspector) FindFunctionCalls() []*ast.FunctionCall {
	var out []*ast.FunctionCall
	for _, n := range insp.nodes {
		if fc, ok := n.(*ast.FunctionCall); ok {
			out = append(out, fc)
		}
	}
	return out
}

// FindParameters returns all parameter references in the AST.
func (insp *Inspector) FindParameters() []*ast.Parameter {
	var out []*ast.Parameter
	for _, n := range insp.nodes {
		if p, ok := n.(*ast.Parameter); ok {
			out = append(out, p)
		}
	}
	return out
}

// FindNodePatterns returns all node patterns in the AST.
func (insp *Inspector) FindNodePatterns() []*ast.NodePattern {
	var out []*ast.NodePattern
	for _, n := range insp.nodes {
		if np, ok := n.(*ast.NodePattern); ok {
			out = append(out, np)
		}
	}
	return out
}

// FindRelationshipPatterns returns all relationship patterns in the AST.
func (insp *Inspector) FindRelationshipPatterns() []*ast.RelationshipPattern {
	var out []*ast.RelationshipPattern
	for _, n := range insp.nodes {
		if rp, ok := n.(*ast.RelationshipPattern); ok {
			out = append(out, rp)
		}
	}
	return out
}

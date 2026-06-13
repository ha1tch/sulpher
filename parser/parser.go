// Package parser implements a recursive-descent parser for Cypher.
//
// The parser follows the openCypher 9 grammar as its specification target.
// It produces an *ast.Query root node and accumulates parse errors as strings
// (matching the tsqlparser error-reporting convention) rather than panicking.
//
// Expression parsing uses the Pratt (top-down operator precedence) technique,
// identical to the approach in tsqlparser.
package parser

import (
	"fmt"
	"strings"
	"github.com/ha1tch/sulpher/ast"
	"github.com/ha1tch/sulpher/lexer"
	"github.com/ha1tch/sulpher/token"
)

// Operator precedence levels — higher number binds tighter.
const (
	_ int = iota
	LOWEST
	OR_PREC   // OR, XOR
	AND_PREC  // AND
	NOT_PREC  // NOT
	COMPARE   // =, <>, <, >, <=, >=
	STRING_OP // STARTS WITH, ENDS WITH, CONTAINS, =~
	IN_PREC   // IN, IS NULL, IS NOT NULL
	SUM       // +, -
	PRODUCT   // *, /, %
	UNARY     // unary -, +
	POWER     // ^
	CALL      // function calls, subscript
	PROPERTY  // .property, [index]
)

var precedences = map[token.Type]int{
	token.OR:        OR_PREC,
	token.XOR:       OR_PREC,
	token.AND:       AND_PREC,
	token.EQ:        COMPARE,
	token.NEQ:       COMPARE,
	token.LT:        COMPARE,
	token.GT:        COMPARE,
	token.LTE:       COMPARE,
	token.GTE:       COMPARE,
	token.TILDE_EQ:  STRING_OP,
	token.IN:        IN_PREC,
	token.IS:        IN_PREC,
	token.STARTS:    STRING_OP,
	token.ENDS:      STRING_OP,
	token.CONTAINS:  STRING_OP,
	token.PLUS:      SUM,
	token.CONCAT_OP: SUM, // || has same precedence as +
	token.MINUS:     SUM,
	token.ASTERISK:  PRODUCT,
	token.SLASH:     PRODUCT,
	token.PERCENT:   PRODUCT,
	token.CARET:     POWER,
	token.LPAREN:    CALL,
	token.LBRACKET:  PROPERTY,
	token.DOT:       PROPERTY,
}

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

// Parser holds parser state.
type Parser struct {
	l      *lexer.Lexer
	errors []string

	curToken      token.Token
	peekToken     token.Token
	peekPeekToken token.Token // two-token lookahead for CALL subquery detection

	prefixParseFns map[token.Type]prefixParseFn
	infixParseFns  map[token.Type]infixParseFn
}

// New creates a new Parser for the given Lexer.
func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		l:      l,
		errors: []string{},
	}

	p.prefixParseFns = make(map[token.Type]prefixParseFn)
	p.registerPrefix(token.IDENT, p.parseIdentifierExpr)
	p.registerPrefix(token.BACKTICK_IDENT, p.parseBacktickIdentExpr)
	p.registerPrefix(token.INT, p.parseIntegerLiteral)
	p.registerPrefix(token.FLOAT, p.parseFloatLiteral)
	p.registerPrefix(token.STRING, p.parseStringLiteral)
	p.registerPrefix(token.TRUE, p.parseBooleanLiteral)
	p.registerPrefix(token.FALSE, p.parseBooleanLiteral)
	p.registerPrefix(token.NULL, p.parseNullLiteral)
	p.registerPrefix(token.PARAMETER, p.parseParameter)
	p.registerPrefix(token.MINUS, p.parsePrefixExpression)
	p.registerPrefix(token.PLUS, p.parsePrefixExpression)
	p.registerPrefix(token.NOT, p.parsePrefixExpression)
	p.registerPrefix(token.LPAREN, p.parseGroupedExpression)
	p.registerPrefix(token.LBRACKET, p.parseListLiteral)
	p.registerPrefix(token.LBRACE, p.parseMapLiteral)
	p.registerPrefix(token.CASE, p.parseCaseExpression)
	p.registerPrefix(token.COUNT, p.parseCountDispatch)
	p.registerPrefix(token.COLLECT, p.parseCollectDispatch)
	p.registerPrefix(token.EXISTS, p.parseExistsSubquery)
	p.registerPrefix(token.SHORTESTPATH, p.parseShortestPathExpr)
	p.registerPrefix(token.ALLSHORTESTPATHS, p.parseShortestPathExpr)
	p.registerPrefix(token.ANY, p.parseQuantifierExpr)
	p.registerPrefix(token.ALL, p.parseQuantifierExpr)
	p.registerPrefix(token.NONE, p.parseQuantifierExpr)
	p.registerPrefix(token.SINGLE, p.parseQuantifierExpr)
	p.registerPrefix(token.FILTER, p.parseQuantifierExpr)

	// Keywords that are commonly used as variable names or property keys.
	// These must be registered as prefix parse functions so the Pratt engine
	// can handle them in expression position — same pattern as tsqlparser.
	for _, kw := range []token.Type{
		// Type system keywords (appear in openCypher type annotations)
		token.BOOLEAN, token.INTEGER, token.FLOAT_KW, token.STRING_KW,
		token.DATE, token.TIME, token.DATETIME, token.LOCALDATETIME,
		token.LOCALTIME, token.DURATION, token.POINT,
		token.NODE, token.RELATIONSHIP, token.MAP, token.LIST, token.PATH,
		token.GRAPH, token.NOTHING, token.ANY_KW,
		// Contextual keywords frequently used as variable names.
		// Note: COUNT is excluded — it has a dedicated parseCountExpression handler.
		// ORDER/SKIP/LIMIT are clause-modifier tokens, not expression identifiers.
		token.ASCENDING, token.ASC, token.DESCENDING, token.DESC,
		token.LOAD, token.CSV, token.FROM, token.HEADERS,
		token.SHOW, token.INDEXES, token.CONSTRAINTS,
		token.PROCEDURES, token.DATABASES, token.DATABASE,
		token.NAMESPACE,
		// Subquery / transaction keywords (Neo4j 5+)
		token.CONCURRENT, token.TRANSACTIONS, token.OF, token.ROWS,
		token.FINISH,
	} {
		p.registerPrefix(kw, p.parseKeywordAsIdentifier)
	}

	p.infixParseFns = make(map[token.Type]infixParseFn)
	p.registerInfix(token.PLUS, p.parseInfixExpression)
	p.registerInfix(token.MINUS, p.parseInfixExpression)
	p.registerInfix(token.ASTERISK, p.parseInfixExpression)
	p.registerInfix(token.SLASH, p.parseInfixExpression)
	p.registerInfix(token.PERCENT, p.parseInfixExpression)
	p.registerInfix(token.CARET, p.parseInfixExpression)
	p.registerInfix(token.EQ, p.parseInfixExpression)
	p.registerInfix(token.NEQ, p.parseInfixExpression)
	p.registerInfix(token.LT, p.parseInfixExpression)
	p.registerInfix(token.GT, p.parseInfixExpression)
	p.registerInfix(token.LTE, p.parseInfixExpression)
	p.registerInfix(token.GTE, p.parseInfixExpression)
	p.registerInfix(token.TILDE_EQ, p.parseStringPredicateInfix)
	p.registerInfix(token.CONCAT_OP, p.parseInfixExpression)
	p.registerInfix(token.AND, p.parseInfixExpression)
	p.registerInfix(token.OR, p.parseInfixExpression)
	p.registerInfix(token.XOR, p.parseInfixExpression)
	p.registerInfix(token.IN, p.parseInExpression)
	p.registerInfix(token.IS, p.parseIsExpression)
	p.registerInfix(token.NOT, p.parseNotInfixExpression) // NOT IN, NOT STARTS WITH, …
	p.registerInfix(token.STARTS, p.parseStringPredicateInfix)
	p.registerInfix(token.ENDS, p.parseStringPredicateInfix)
	p.registerInfix(token.CONTAINS, p.parseStringPredicateInfix)
	p.registerInfix(token.DOT, p.parsePropertyAccess)
	p.registerInfix(token.LBRACKET, p.parseDynamicAccessOrSlice)

	// Prime the three-token lookahead.
	p.nextToken()
	p.nextToken()
	p.nextToken()

	return p
}

// Errors returns all parse errors accumulated so far.
func (p *Parser) Errors() []string {
	return p.errors
}

// ParseQuery parses a complete Cypher query and returns the AST root.
func (p *Parser) ParseQuery() *ast.Query {
	query := &ast.Query{}

	first := p.parseSingleQuery()
	query.Parts = append(query.Parts, first)

	for p.curTokenIs(token.UNION) {
		unionTok := p.curToken
		all := false
		p.nextToken()
		if p.curTokenIs(token.ALL) {
			all = true
			p.nextToken()
		}
		query.Union = append(query.Union, &ast.UnionPart{Token: unionTok, All: all})
		query.Parts = append(query.Parts, p.parseSingleQuery())
	}

	return query
}

// parseSingleQuery parses one arm of a UNION query.
func (p *Parser) parseSingleQuery() *ast.SingleQuery {
	sq := &ast.SingleQuery{}
	for !p.curTokenIs(token.EOF) && !p.curTokenIs(token.UNION) {
		clause := p.parseClause()
		if clause != nil {
			sq.Clauses = append(sq.Clauses, clause)
		} else {
			// Skip unrecognised token to avoid infinite loops.
			p.nextToken()
		}
	}
	return sq
}

// parseClause dispatches to the appropriate clause parser based on the current token.
func (p *Parser) parseClause() ast.Statement {
	switch p.curToken.Type {
	case token.MATCH:
		return p.parseMatchClause()
	case token.OPTIONAL:
		return p.parseOptionalMatch()
	case token.WITH:
		return p.parseWithClause()
	case token.UNWIND:
		return p.parseUnwindClause()
	case token.CALL:
		if p.isCallSubquery() {
			return p.parseCallSubquery()
		}
		return p.parseCallClause()
	case token.CREATE:
		return p.parseCreateClause()
	case token.MERGE:
		return p.parseMergeClause()
	case token.SET:
		return p.parseSetClause()
	case token.DELETE:
		return p.parseDeleteClause()
	case token.DETACH:
		return p.parseDetachDelete()
	case token.REMOVE:
		return p.parseRemoveClause()
	case token.FOREACH:
		return p.parseForeachClause()
	case token.RETURN:
		return p.parseReturnClause()
	case token.LOAD:
		return p.parseLoadCSVClause()
	case token.FINISH:
		return p.parseFinishClause()
	default:
		return nil
	}
}

// -----------------------------------------------------------------------------
// Clause parsers
// -----------------------------------------------------------------------------


func (p *Parser) parseQualifiedName() *ast.QualifiedName {
	qn := &ast.QualifiedName{}
	qn.Parts = append(qn.Parts, p.parseIdentifierNode())
	for p.curTokenIs(token.DOT) {
		p.nextToken() // consume '.'
		qn.Parts = append(qn.Parts, p.parseIdentifierNode())
	}
	return qn
}

// -----------------------------------------------------------------------------
// Token management
// -----------------------------------------------------------------------------

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.peekPeekToken
	p.peekPeekToken = p.l.NextToken()
}

func (p *Parser) curTokenIs(t token.Type) bool {
	return p.curToken.Type == t
}

// isIdentToken returns true when the current token can start or form an
// identifier: a bare IDENT, a backtick-quoted identifier, or any keyword
// token used in identifier position (variable names, property keys, labels).
func (p *Parser) isIdentToken() bool {
	return p.curToken.Type == token.IDENT ||
		p.curToken.Type == token.BACKTICK_IDENT ||
		p.curToken.Type.IsKeyword()
}

func (p *Parser) peekTokenIs(t token.Type) bool {
	return p.peekToken.Type == t
}

func (p *Parser) peekPeekTokenIs(t token.Type) bool {
	return p.peekPeekToken.Type == t
}

func (p *Parser) expectPeek(t token.Type) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}

// expect consumes the current token if it matches t, otherwise records an error.
func (p *Parser) expect(t token.Type) bool {
	if p.curTokenIs(t) {
		p.nextToken()
		return true
	}
	p.errorf(p.curToken, "expected %s, got %s", t.String(), p.curToken.Type.String())
	return false
}

func (p *Parser) curPrecedence() int {
	if prec, ok := precedences[p.curToken.Type]; ok {
		return prec
	}
	return LOWEST
}

func (p *Parser) registerPrefix(t token.Type, fn prefixParseFn) {
	p.prefixParseFns[t] = fn
}

func (p *Parser) registerInfix(t token.Type, fn infixParseFn) {
	p.infixParseFns[t] = fn
}

// isClauseStart returns true if the current token starts a new clause,
// which terminates expression parsing in contexts where expressions are
// followed by clause keywords.
func (p *Parser) isClauseStart() bool {
	switch p.curToken.Type {
	case token.MATCH, token.OPTIONAL, token.WITH, token.UNWIND, token.CALL,
		token.LOAD, token.FINISH,
		token.CREATE, token.MERGE, token.SET, token.DELETE, token.DETACH,
		token.REMOVE, token.FOREACH, token.RETURN, token.UNION, token.EOF,
		token.SEMICOLON:
		return true
	}
	return false
}

// -----------------------------------------------------------------------------
// Error reporting
// -----------------------------------------------------------------------------

func (p *Parser) errorf(tok token.Token, format string, args ...interface{}) {
	msg := fmt.Sprintf("[line %d, col %d] "+format, append([]interface{}{tok.Line, tok.Column}, args...)...)
	p.errors = append(p.errors, msg)
}

func (p *Parser) peekError(t token.Type) {
	msg := fmt.Sprintf("[line %d, col %d] expected next token to be %s, got %s instead",
		p.peekToken.Line, p.peekToken.Column, t.String(), p.peekToken.Type.String())
	p.errors = append(p.errors, msg)
}

func (p *Parser) noPrefixParseFnError(tok token.Token) {
	if tok.Type == token.EOF {
		return
	}
	msg := fmt.Sprintf("[line %d, col %d] no prefix parse function for %s found",
		tok.Line, tok.Column, tok.Type.String())
	p.errors = append(p.errors, msg)
}

// -----------------------------------------------------------------------------
// String utilities
// -----------------------------------------------------------------------------

func unescapeString(s string) string {
	var sb strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case 'r':
				sb.WriteByte('\r')
			case '\'':
				sb.WriteByte('\'')
			case '"':
				sb.WriteByte('"')
			case '\\':
				sb.WriteByte('\\')
			default:
				sb.WriteByte('\\')
				sb.WriteByte(s[i])
			}
		} else {
			sb.WriteByte(s[i])
		}
		i++
	}
	return sb.String()
}

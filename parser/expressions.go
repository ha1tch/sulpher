// Pratt expression parser for sulpher.
//
// Implements top-down operator precedence parsing for all Cypher
// expression forms: literals, operators, function calls, property
// access, list comprehensions, CASE, EXISTS subqueries, quantifiers,
// and path functions.

package parser

import (
	"strconv"
	"strings"
	"github.com/ha1tch/sulpher/ast"
	"github.com/ha1tch/sulpher/token"
)

func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefixFn := p.prefixParseFns[p.curToken.Type]
	if prefixFn == nil {
		p.noPrefixParseFnError(p.curToken)
		return nil
	}
	leftExp := prefixFn()

	for !p.isClauseStart() && precedence < p.curPrecedence() {
		infixFn := p.infixParseFns[p.curToken.Type]
		if infixFn == nil {
			return leftExp
		}
		leftExp = infixFn(leftExp)
	}
	return leftExp
}

func (p *Parser) parseExpressionList() []ast.Expression {
	var exprs []ast.Expression
	exprs = append(exprs, p.parseExpression(LOWEST))
	for p.curTokenIs(token.COMMA) {
		p.nextToken()
		exprs = append(exprs, p.parseExpression(LOWEST))
	}
	return exprs
}

func (p *Parser) parseIdentifierExpr() ast.Expression {
	// reduce() has special accumulator syntax — detect by name before LPAREN.
	if p.peekTokenIs(token.LPAREN) {
		if strings.EqualFold(p.curToken.Literal, "reduce") {
			return p.parseReduceExpression()
		}
		return p.parseFunctionCall()
	}
	return p.parseIdentifierNode()
}

func (p *Parser) parseBacktickIdentExpr() ast.Expression {
	return p.parseIdentifierNode()
}

// parseKeywordAsIdentifier treats a keyword token as an identifier in
// expression context — e.g. a variable named "list", "node", "path".
// Matches the tsqlparser pattern for handling keyword/identifier conflicts.
func (p *Parser) parseKeywordAsIdentifier() ast.Expression {
	return p.parseIdentifierNode()
}

// parseIdentifierNode consumes the current token as an identifier.
// Accepts IDENT, BACKTICK_IDENT, and any keyword token used in identifier
// position (e.g. a variable named "list", "node", "path", "type").
func (p *Parser) parseIdentifierNode() *ast.Identifier {
	ident := &ast.Identifier{Token: p.curToken}
	if p.curTokenIs(token.BACKTICK_IDENT) {
		ident.Value = p.curToken.Literal
		ident.Backtick = true
	} else {
		ident.Value = p.curToken.Literal
	}
	p.nextToken()
	return ident
}

func (p *Parser) parseIntegerLiteralNode() *ast.IntegerLiteral {
	tok := p.curToken
	// ParseInt with base 0 auto-detects hex (0x), octal (0o), and decimal.
	val, err := strconv.ParseInt(tok.Literal, 0, 64)
	if err != nil {
		p.errorf(tok, "could not parse %q as integer", tok.Literal)
	}
	p.nextToken()
	return &ast.IntegerLiteral{Token: tok, Value: val}
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	return p.parseIntegerLiteralNode()
}

func (p *Parser) parseFloatLiteral() ast.Expression {
	tok := p.curToken
	val, err := strconv.ParseFloat(tok.Literal, 64)
	if err != nil {
		p.errorf(tok, "could not parse %q as float", tok.Literal)
	}
	p.nextToken()
	return &ast.FloatLiteral{Token: tok, Value: val}
}

func (p *Parser) parseStringLiteral() ast.Expression {
	tok := p.curToken
	// Strip surrounding quotes and resolve escape sequences.
	raw := tok.Literal
	if len(raw) >= 2 {
		raw = raw[1 : len(raw)-1]
	}
	raw = unescapeString(raw)
	p.nextToken()
	return &ast.StringLiteral{Token: tok, Value: raw}
}

func (p *Parser) parseBooleanLiteral() ast.Expression {
	tok := p.curToken
	p.nextToken()
	return &ast.BooleanLiteral{Token: tok, Value: tok.Type == token.TRUE}
}

func (p *Parser) parseNullLiteral() ast.Expression {
	tok := p.curToken
	p.nextToken()
	return &ast.NullLiteral{Token: tok}
}

func (p *Parser) parseParameter() ast.Expression {
	tok := p.curToken
	name := tok.Literal
	if len(name) > 1 && name[0] == '$' {
		name = name[1:]
	}
	p.nextToken()
	return &ast.Parameter{Token: tok, Name: name}
}

func (p *Parser) parsePrefixExpression() ast.Expression {
	tok := p.curToken
	op := tok.Literal
	p.nextToken()
	right := p.parseExpression(NOT_PREC)
	return &ast.PrefixExpression{Token: tok, Operator: op, Right: right}
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken() // consume '('
	expr := p.parseExpression(LOWEST)
	p.expect(token.RPAREN)
	return expr
}

func (p *Parser) parseListLiteral() ast.Expression {
	tok := p.curToken
	p.nextToken() // consume '['

	// Pattern comprehension: [(a)-[r]->(b) WHERE pred | expr]
	// A node pattern always starts with '('.
	if p.curTokenIs(token.LPAREN) {
		return p.finishPatternComprehension(tok)
	}

	// List comprehension: [var IN expr WHERE pred | mapExpr]
	// Detect: current token is an identifier AND peek is IN keyword.
	if p.isIdentToken() && p.peekTokenIs(token.IN) {
		return p.finishListComprehension(tok)
	}

	list := &ast.ListLiteral{Token: tok}
	if !p.curTokenIs(token.RBRACKET) {
		list.Elements = p.parseExpressionList()
	}
	p.expect(token.RBRACKET)
	return list
}

// finishPatternComprehension parses [(a)-[r]->(b) WHERE pred | mapExpr].
// Called after the opening '[' has been consumed and curToken is '('.
func (p *Parser) finishPatternComprehension(tok token.Token) ast.Expression {
	pc := &ast.PatternComprehension{Token: tok}
	pc.Pattern = p.parsePatternPart()
	if p.curTokenIs(token.WHERE) {
		p.nextToken()
		pc.Where = p.parseExpression(LOWEST)
	}
	p.expect(token.PIPE)
	pc.MapExpr = p.parseExpression(LOWEST)
	p.expect(token.RBRACKET)
	return pc
}

func (p *Parser) finishListComprehension(tok token.Token) ast.Expression {
	lc := &ast.ListComprehension{Token: tok}
	lc.Variable = p.parseIdentifierNode() // consumes the var name
	p.expect(token.IN)                    // consumes IN
	lc.InExpr = p.parseExpression(LOWEST)
	if p.curTokenIs(token.WHERE) {
		p.nextToken()
		lc.Where = p.parseExpression(LOWEST)
	}
	if p.curTokenIs(token.PIPE) {
		p.nextToken()
		lc.MapExpr = p.parseExpression(LOWEST)
	}
	p.expect(token.RBRACKET)
	return lc
}

func (p *Parser) parseMapLiteral() ast.Expression {
	tok := p.curToken
	p.nextToken() // consume '{'
	m := &ast.MapLiteral{Token: tok}
	for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		key := p.parseIdentifierNode()
		p.expect(token.COLON)
		val := p.parseExpression(LOWEST)
		m.Pairs = append(m.Pairs, &ast.MapPair{Key: key, Value: val})
		if p.curTokenIs(token.COMMA) {
			p.nextToken()
		}
	}
	p.expect(token.RBRACE)
	return m
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	tok := p.curToken
	op := tok.Literal
	prec := p.curPrecedence()
	p.nextToken()
	right := p.parseExpression(prec)
	return &ast.InfixExpression{Token: tok, Left: left, Operator: op, Right: right}
}

func (p *Parser) parseInExpression(left ast.Expression) ast.Expression {
	tok := p.curToken
	p.nextToken()
	right := p.parseExpression(IN_PREC)
	return &ast.InExpression{Token: tok, Left: left, Right: right}
}

func (p *Parser) parseIsExpression(left ast.Expression) ast.Expression {
	tok := p.curToken
	p.nextToken() // consume IS
	not := false
	if p.curTokenIs(token.NOT) {
		not = true
		p.nextToken()
	}
	p.expect(token.NULL)
	return &ast.IsNullExpression{Token: tok, Expr: left, Not: not}
}

func (p *Parser) parseNotInfixExpression(left ast.Expression) ast.Expression {
	tok := p.curToken
	p.nextToken() // consume NOT
	switch p.curToken.Type {
	case token.IN:
		p.nextToken()
		right := p.parseExpression(IN_PREC)
		return &ast.InExpression{Token: tok, Left: left, Right: right, Not: true}
	case token.STARTS:
		return p.parseStringPredicateInfixNot(left, tok, true)
	case token.ENDS:
		return p.parseStringPredicateInfixNot(left, tok, true)
	case token.CONTAINS:
		return p.parseStringPredicateInfixNot(left, tok, true)
	case token.TILDE_EQ:
		return p.parseStringPredicateInfixNot(left, tok, true)
	}
	// Fallback: treat as a standalone NOT prefix on right side.
	right := p.parseExpression(NOT_PREC)
	return &ast.InfixExpression{Token: tok, Left: left, Operator: "NOT", Right: right}
}

func (p *Parser) parseStringPredicateInfix(left ast.Expression) ast.Expression {
	return p.parseStringPredicateInfixNot(left, p.curToken, false)
}

func (p *Parser) parseStringPredicateInfixNot(left ast.Expression, tok token.Token, not bool) ast.Expression {
	pred := tok.Literal
	switch tok.Type {
	case token.STARTS:
		p.nextToken() // consume STARTS
		p.expect(token.WITH)
		pred = "STARTS WITH"
	case token.ENDS:
		p.nextToken() // consume ENDS
		p.expect(token.WITH)
		pred = "ENDS WITH"
	case token.CONTAINS:
		p.nextToken() // consume CONTAINS
		pred = "CONTAINS"
	case token.TILDE_EQ:
		p.nextToken()
		pred = "=~"
	}
	right := p.parseExpression(STRING_OP)
	return &ast.StringPredicate{Token: tok, Left: left, Predicate: pred, Right: right, Not: not}
}

func (p *Parser) parsePropertyAccess(left ast.Expression) ast.Expression {
	tok := p.curToken
	p.nextToken() // consume '.'
	prop := p.parseIdentifierNode()
	return &ast.PropertyAccess{Token: tok, Object: left, Property: prop}
}

func (p *Parser) parseDynamicAccessOrSlice(left ast.Expression) ast.Expression {
	tok := p.curToken
	p.nextToken() // consume '['
	if p.curTokenIs(token.DOTDOT) {
		// [..to]
		p.nextToken()
		var to ast.Expression
		if !p.curTokenIs(token.RBRACKET) {
			to = p.parseExpression(LOWEST)
		}
		p.expect(token.RBRACKET)
		return &ast.ListSlice{Token: tok, List: left, To: to}
	}
	expr := p.parseExpression(LOWEST)
	if p.curTokenIs(token.DOTDOT) {
		// [from..to] or [from..]
		p.nextToken()
		var to ast.Expression
		if !p.curTokenIs(token.RBRACKET) {
			to = p.parseExpression(LOWEST)
		}
		p.expect(token.RBRACKET)
		return &ast.ListSlice{Token: tok, List: left, From: expr, To: to}
	}
	p.expect(token.RBRACKET)
	return &ast.DynamicPropertyAccess{Token: tok, Object: left, Key: expr}
}

func (p *Parser) parseFunctionCall() ast.Expression {
	tok := p.curToken
	name := p.parseQualifiedName()
	fc := &ast.FunctionCall{Token: tok, Name: name}
	p.expect(token.LPAREN)
	if p.curTokenIs(token.DISTINCT) {
		fc.Distinct = true
		p.nextToken()
	}
	if p.curTokenIs(token.ASTERISK) {
		// count(*)
		fc.Arguments = append(fc.Arguments, &ast.CountStar{Token: p.curToken})
		p.nextToken()
	} else if !p.curTokenIs(token.RPAREN) {
		fc.Arguments = p.parseExpressionList()
	}
	p.expect(token.RPAREN)
	return fc
}

func (p *Parser) parseCountExpression() ast.Expression {
	tok := p.curToken
	p.nextToken() // consume COUNT
	// COUNT(*) or COUNT(DISTINCT expr)
	fc := &ast.FunctionCall{
		Token: tok,
		Name:  &ast.QualifiedName{Parts: []*ast.Identifier{{Token: tok, Value: "count"}}},
	}
	p.expect(token.LPAREN)
	if p.curTokenIs(token.DISTINCT) {
		fc.Distinct = true
		p.nextToken()
	}
	if p.curTokenIs(token.ASTERISK) {
		fc.Arguments = append(fc.Arguments, &ast.CountStar{Token: p.curToken})
		p.nextToken()
	} else {
		fc.Arguments = p.parseExpressionList()
	}
	p.expect(token.RPAREN)
	return fc
}

func (p *Parser) parseCaseExpression() ast.Expression {
	tok := p.curToken
	p.nextToken() // consume CASE
	expr := &ast.CaseExpression{Token: tok}
	// Simple CASE: CASE expr WHEN … (operand is NOT a WHEN token)
	if !p.curTokenIs(token.WHEN) {
		expr.Operand = p.parseExpression(LOWEST)
	}
	for p.curTokenIs(token.WHEN) {
		p.nextToken()
		when := p.parseExpression(LOWEST)
		p.expect(token.THEN)
		then := p.parseExpression(LOWEST)
		expr.Alternatives = append(expr.Alternatives, &ast.CaseWhen{When: when, Then: then})
	}
	if p.curTokenIs(token.ELSE) {
		p.nextToken()
		expr.Default = p.parseExpression(LOWEST)
	}
	p.expect(token.END)
	return expr
}

func (p *Parser) parseExistsSubquery() ast.Expression {
	tok := p.curToken
	p.nextToken() // consume EXISTS

	// Detect deprecated exists(n.prop) form — caller wrote exists( rather than exists {.
	// The property-predicate form was removed in openCypher 9; use IS NOT NULL instead.
	if p.curTokenIs(token.LPAREN) {
		p.errorf(tok,
			"exists() with a property argument is not supported; "+
			"use IS NOT NULL instead: e.g. `n.prop IS NOT NULL`")
		// Consume to the matching ) to suppress cascading errors.
		depth := 1
		for depth > 0 && !p.curTokenIs(token.EOF) {
			p.nextToken()
			if p.curTokenIs(token.LPAREN) {
				depth++
			}
			if p.curTokenIs(token.RPAREN) {
				depth--
			}
		}
		if !p.curTokenIs(token.EOF) {
			p.nextToken() // consume the closing )
		}
		return &ast.BooleanLiteral{Token: tok, Value: false} // sentinel
	}

	p.expect(token.LBRACE)

	// EXISTS supports two forms:
	//   EXISTS { MATCH (n)-[r]->(m) WHERE … }   — full clause form
	//   EXISTS { (n)-[r]->(m) }                 — shorthand pattern form
	//
	// In the shorthand form the content starts directly with a node pattern.
	// We detect this by checking whether the first token inside the braces
	// is a clause keyword or a node pattern opener.
	query := &ast.Query{}
	sq := &ast.SingleQuery{}

	if p.curTokenIs(token.LPAREN) {
		// Shorthand: parse a bare pattern as an implicit MATCH clause.
		matchTok := p.curToken
		pat := p.parsePattern()
		var where ast.Expression
		if p.curTokenIs(token.WHERE) {
			p.nextToken()
			where = p.parseExpression(LOWEST)
		}
		sq.Clauses = append(sq.Clauses, &ast.MatchClause{
			Token:   matchTok,
			Pattern: pat,
			Where:   where,
		})
	} else {
		// Full clause form: parse clauses until we hit }.
		for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
			clause := p.parseClause()
			if clause != nil {
				sq.Clauses = append(sq.Clauses, clause)
			} else {
				p.nextToken() // skip unrecognised token
			}
		}
	}

	query.Parts = append(query.Parts, sq)
	p.expect(token.RBRACE)
	return &ast.ExistsSubquery{Token: tok, Query: query}
}

func (p *Parser) parseShortestPathExpr() ast.Expression {
	tok := p.curToken
	all := tok.Type == token.ALLSHORTESTPATHS
	p.nextToken() // consume token
	p.expect(token.LPAREN)
	part := p.parsePatternPart()
	p.expect(token.RPAREN)
	return &ast.ShortestPathExpression{Token: tok, All: all, Pattern: part}
}

func (p *Parser) parseQuantifierExpr() ast.Expression {
	tok := p.curToken
	quantifier := strings.ToUpper(tok.Literal)
	p.nextToken() // consume quantifier keyword
	p.expect(token.LPAREN)
	variable := p.parseIdentifierNode()
	p.expect(token.IN)
	inExpr := p.parseExpression(LOWEST)
	var where ast.Expression
	if p.curTokenIs(token.WHERE) {
		p.nextToken()
		where = p.parseExpression(LOWEST)
	}
	p.expect(token.RPAREN)
	return &ast.QuantifierExpression{
		Token:      tok,
		Quantifier: quantifier,
		Variable:   variable,
		InExpr:     inExpr,
		Where:      where,
	}
}

// -----------------------------------------------------------------------------
// Name helpers
// -----------------------------------------------------------------------------


// parseCountSubquery parses COUNT { … } — a subquery expression distinct
// from the count() aggregate function.
func (p *Parser) parseCountSubquery() ast.Expression {
	tok := p.curToken
	p.nextToken() // consume COUNT
	p.expect(token.LBRACE)
	body := p.parseSubqueryBody()
	p.expect(token.RBRACE)
	return &ast.CountSubquery{Token: tok, Body: body}
}

// parseCollectDispatch routes COLLECT to either the subquery parser
// (COLLECT { … }) or a generic function call (collect(expr)).
func (p *Parser) parseCollectDispatch() ast.Expression {
	if p.peekTokenIs(token.LBRACE) {
		return p.parseCollectSubquery()
	}
	// collect() aggregate — treat as a regular function call
	return p.parseFunctionCall()
}

// parseCollectSubquery parses COLLECT { … } — a subquery expression that
// returns a list of values.
func (p *Parser) parseCollectSubquery() ast.Expression {
	tok := p.curToken
	p.nextToken() // consume COLLECT
	p.expect(token.LBRACE)
	body := p.parseSubqueryBody()
	p.expect(token.RBRACE)
	return &ast.CollectSubquery{Token: tok, Body: body}
}

// parseReduceExpression parses reduce(acc = seed, x IN list | expr).
// Called from parseIdentifierExpr when the identifier is "reduce".
func (p *Parser) parseReduceExpression() ast.Expression {
	tok := p.curToken // the "reduce" IDENT token
	p.nextToken()     // consume "reduce"
	p.expect(token.LPAREN)

	r := &ast.ReduceExpression{Token: tok}

	// accumulator = seed
	r.Accumulator = p.parseIdentifierNode()
	p.expect(token.EQ)
	r.Seed = p.parseExpression(LOWEST)

	p.expect(token.COMMA)

	// variable IN list
	r.Variable = p.parseIdentifierNode()
	p.expect(token.IN)
	r.InExpr = p.parseExpression(LOWEST)

	// | mapExpr
	p.expect(token.PIPE)
	r.MapExpr = p.parseExpression(LOWEST)

	p.expect(token.RPAREN)
	return r
}

// parseCountDispatch routes COUNT to either the aggregate function parser
// (COUNT(*), COUNT(expr)) or the subquery expression parser (COUNT { … }).
func (p *Parser) parseCountDispatch() ast.Expression {
	if p.peekTokenIs(token.LBRACE) {
		return p.parseCountSubquery()
	}
	return p.parseCountExpression()
}

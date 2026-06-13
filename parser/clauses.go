// Clause parsers for sulpher — MATCH, CREATE, MERGE, SET, DELETE, REMOVE,
// FOREACH, RETURN, WITH, UNWIND, CALL, and projection/sort helpers.

package parser

import (
	"strings"
	"github.com/ha1tch/sulpher/ast"
	"github.com/ha1tch/sulpher/token"
)

func (p *Parser) parseMatchClause() *ast.MatchClause {
	clause := &ast.MatchClause{Token: p.curToken}
	p.nextToken() // consume MATCH
	clause.Pattern = p.parsePattern()
	if p.curTokenIs(token.WHERE) {
		p.nextToken()
		clause.Where = p.parseExpression(LOWEST)
	}
	return clause
}

func (p *Parser) parseOptionalMatch() *ast.MatchClause {
	optTok := p.curToken
	p.nextToken() // consume OPTIONAL
	if !p.curTokenIs(token.MATCH) {
		p.errorf(optTok, "expected MATCH after OPTIONAL")
		return nil
	}
	clause := p.parseMatchClause()
	clause.Optional = true
	return clause
}

func (p *Parser) parseWithClause() *ast.WithClause {
	clause := &ast.WithClause{Token: p.curToken}
	p.nextToken() // consume WITH
	if p.curTokenIs(token.DISTINCT) {
		clause.Distinct = true
		p.nextToken()
	}
	clause.Items = p.parseProjectionItems()
	clause.OrderBy, clause.Skip, clause.Limit = p.parseOrderSkipLimit()
	if p.curTokenIs(token.WHERE) {
		p.nextToken()
		clause.Where = p.parseExpression(LOWEST)
	}
	return clause
}

func (p *Parser) parseUnwindClause() *ast.UnwindClause {
	clause := &ast.UnwindClause{Token: p.curToken}
	p.nextToken() // consume UNWIND
	clause.Expr = p.parseExpression(LOWEST)
	if !p.expect(token.AS) {
		return clause
	}
	if !p.isIdentToken() {
		p.errorf(p.curToken, "expected variable name after AS")
		return clause
	}
	clause.Alias = p.parseIdentifierNode()
	return clause
}

func (p *Parser) parseCreateClause() *ast.CreateClause {
	clause := &ast.CreateClause{Token: p.curToken}
	p.nextToken() // consume CREATE
	clause.Pattern = p.parsePattern()
	return clause
}

func (p *Parser) parseMergeClause() *ast.MergeClause {
	clause := &ast.MergeClause{Token: p.curToken}
	p.nextToken() // consume MERGE
	clause.Pattern = p.parsePatternPart()
	for p.curTokenIs(token.ON) {
		p.nextToken() // consume ON
		if p.curTokenIs(token.MATCH) {
			p.nextToken() // consume MATCH
			if p.curTokenIs(token.SET) {
				p.nextToken()
				clause.OnMatch = append(clause.OnMatch, p.parseSetItems()...)
			}
		} else if p.curTokenIs(token.CREATE) {
			p.nextToken() // consume CREATE
			if p.curTokenIs(token.SET) {
				p.nextToken()
				clause.OnCreate = append(clause.OnCreate, p.parseSetItems()...)
			}
		}
	}
	return clause
}

func (p *Parser) parseSetClause() *ast.SetClause {
	clause := &ast.SetClause{Token: p.curToken}
	p.nextToken() // consume SET
	clause.Items = p.parseSetItems()
	return clause
}

func (p *Parser) parseSetItems() []*ast.SetItem {
	var items []*ast.SetItem
	items = append(items, p.parseSetItem())
	for p.curTokenIs(token.COMMA) {
		p.nextToken()
		items = append(items, p.parseSetItem())
	}
	return items
}

func (p *Parser) parseSetItem() *ast.SetItem {
	item := &ast.SetItem{}
	// Parse only the target (property access, label expression, or node ref).
	// Stop before comparison operators so that "n.x = val" doesn't get consumed
	// as a single infix expression. CALL precedence allows function calls and
	// subscript access in the target position but stops at EQ/PLUS/COLON.
	item.Target = p.parseExpression(CALL)

	switch p.curToken.Type {
	case token.EQ:
		item.Operator = "="
		p.nextToken()
		item.Value = p.parseExpression(LOWEST)
	case token.PLUS:
		// += property merge: lexer emits PLUS then EQ as two separate tokens.
		if p.peekTokenIs(token.EQ) {
			item.Operator = "+="
			p.nextToken() // consume +
			p.nextToken() // consume =
			item.Value = p.parseExpression(LOWEST)
		} else {
			p.errorf(p.curToken, "unexpected + in SET item")
		}
	case token.COLON:
		// Label addition: n:Label
		item.Operator = ":"
		item.Value = p.parseLabelAddition()
	default:
		p.errorf(p.curToken, "unexpected token in SET item: %s", p.curToken.Type)
	}
	return item
}

func (p *Parser) parseLabelAddition() ast.Expression {
	// Consume one or more :Label sequences.
	le := &ast.LabelExpression{Token: p.curToken}
	for p.curTokenIs(token.COLON) {
		p.nextToken() // consume ':'
		if p.isIdentToken() {
			le.Labels = append(le.Labels, p.parseIdentifierNode())
		}
	}
	return le
}

func (p *Parser) parseDeleteClause() *ast.DeleteClause {
	clause := &ast.DeleteClause{Token: p.curToken}
	p.nextToken() // consume DELETE
	clause.Exprs = p.parseExpressionList()
	return clause
}

func (p *Parser) parseDetachDelete() *ast.DeleteClause {
	tok := p.curToken
	p.nextToken() // consume DETACH
	if !p.curTokenIs(token.DELETE) {
		p.errorf(tok, "expected DELETE after DETACH")
		return nil
	}
	clause := p.parseDeleteClause()
	clause.Detach = true
	return clause
}

func (p *Parser) parseRemoveClause() *ast.RemoveClause {
	clause := &ast.RemoveClause{Token: p.curToken}
	p.nextToken() // consume REMOVE
	item := &ast.RemoveItem{Target: p.parseExpression(LOWEST)}
	clause.Items = append(clause.Items, item)
	for p.curTokenIs(token.COMMA) {
		p.nextToken()
		clause.Items = append(clause.Items, &ast.RemoveItem{Target: p.parseExpression(LOWEST)})
	}
	return clause
}

func (p *Parser) parseForeachClause() *ast.ForeachClause {
	clause := &ast.ForeachClause{Token: p.curToken}
	p.nextToken() // consume FOREACH
	p.expect(token.LPAREN)
	clause.Var = p.parseIdentifierNode()
	p.expect(token.IN)
	clause.InExpr = p.parseExpression(LOWEST)
	p.expect(token.PIPE)
	for !p.curTokenIs(token.RPAREN) && !p.curTokenIs(token.EOF) {
		c := p.parseClause()
		if c != nil {
			clause.Clauses = append(clause.Clauses, c)
		} else {
			p.nextToken()
		}
	}
	p.expect(token.RPAREN)
	return clause
}

func (p *Parser) parseReturnClause() *ast.ReturnClause {
	clause := &ast.ReturnClause{Token: p.curToken}
	p.nextToken() // consume RETURN
	if p.curTokenIs(token.DISTINCT) {
		clause.Distinct = true
		p.nextToken()
	}
	// Validate before parsing: if the next token is a clause boundary or EOF,
	// the RETURN has no projection items, which is a syntax error.
	if p.isClauseStart() || p.curTokenIs(token.EOF) || p.curTokenIs(token.SEMICOLON) {
		p.errorf(clause.Token, "RETURN clause must have at least one item")
		return clause
	}
	clause.Items = p.parseProjectionItems()
	clause.OrderBy, clause.Skip, clause.Limit = p.parseOrderSkipLimit()
	return clause
}

func (p *Parser) parseCallClause() *ast.CallClause {
	clause := &ast.CallClause{Token: p.curToken}
	p.nextToken() // consume CALL
	clause.ProcedureName = p.parseQualifiedName()
	if p.curTokenIs(token.LPAREN) {
		p.nextToken()
		if !p.curTokenIs(token.RPAREN) {
			clause.Args = p.parseExpressionList()
		}
		p.expect(token.RPAREN)
	}
	if p.curTokenIs(token.YIELD) {
		p.nextToken()
		clause.Yield = p.parseYieldItems()
		if p.curTokenIs(token.WHERE) {
			p.nextToken()
			clause.Where = p.parseExpression(LOWEST)
		}
	}
	return clause
}

// -----------------------------------------------------------------------------
// Projection helpers
// -----------------------------------------------------------------------------

func (p *Parser) parseProjectionItems() []*ast.ProjectionItem {
	var items []*ast.ProjectionItem
	if p.curTokenIs(token.ASTERISK) {
		items = append(items, &ast.ProjectionItem{Star: true, Expr: &ast.Identifier{Token: p.curToken, Value: "*"}})
		p.nextToken()
		return items
	}
	items = append(items, p.parseProjectionItem())
	for p.curTokenIs(token.COMMA) {
		p.nextToken()
		items = append(items, p.parseProjectionItem())
	}
	return items
}

func (p *Parser) parseProjectionItem() *ast.ProjectionItem {
	item := &ast.ProjectionItem{}
	item.Expr = p.parseExpression(LOWEST)
	if p.curTokenIs(token.AS) {
		p.nextToken()
		item.Alias = p.parseIdentifierNode()
	}
	return item
}

func (p *Parser) parseYieldItems() []*ast.YieldItem {
	var items []*ast.YieldItem
	items = append(items, p.parseYieldItem())
	for p.curTokenIs(token.COMMA) {
		p.nextToken()
		items = append(items, p.parseYieldItem())
	}
	return items
}

func (p *Parser) parseYieldItem() *ast.YieldItem {
	item := &ast.YieldItem{Name: p.parseIdentifierNode()}
	if p.curTokenIs(token.AS) {
		p.nextToken()
		item.Alias = p.parseIdentifierNode()
	}
	return item
}

func (p *Parser) parseOrderSkipLimit() ([]*ast.SortItem, ast.Expression, ast.Expression) {
	var orderBy []*ast.SortItem
	var skip, limit ast.Expression
	if p.curTokenIs(token.ORDER) {
		p.nextToken()
		p.expect(token.BY)
		orderBy = append(orderBy, p.parseSortItem())
		for p.curTokenIs(token.COMMA) {
			p.nextToken()
			orderBy = append(orderBy, p.parseSortItem())
		}
	}
	if p.curTokenIs(token.SKIP) {
		p.nextToken()
		skip = p.parseExpression(LOWEST)
	}
	if p.curTokenIs(token.LIMIT) {
		p.nextToken()
		limit = p.parseExpression(LOWEST)
	}
	return orderBy, skip, limit
}

func (p *Parser) parseSortItem() *ast.SortItem {
	item := &ast.SortItem{Expr: p.parseExpression(LOWEST)}
	switch p.curToken.Type {
	case token.DESC, token.DESCENDING:
		item.Descending = true
		p.nextToken()
	case token.ASC, token.ASCENDING:
		p.nextToken()
	}
	return item
}

// -----------------------------------------------------------------------------
// Pattern parsers
// -----------------------------------------------------------------------------


// parseLoadCSVClause parses LOAD CSV [WITH HEADERS] FROM expr AS var
// [FIELDTERMINATOR expr].
func (p *Parser) parseLoadCSVClause() *ast.LoadCSVClause {
	clause := &ast.LoadCSVClause{Token: p.curToken}
	p.nextToken() // consume LOAD
	p.expect(token.CSV)

	// WITH HEADERS (optional)
	if p.curTokenIs(token.WITH) {
		p.nextToken() // consume WITH
		if p.curTokenIs(token.HEADERS) {
			clause.WithHeaders = true
			p.nextToken() // consume HEADERS
		}
	}

	p.expect(token.FROM)
	clause.URL = p.parseExpression(LOWEST)
	p.expect(token.AS)
	clause.Alias = p.parseIdentifierNode()

	// FIELDTERMINATOR expr (optional)
	if p.curTokenIs(token.IDENT) &&
		strings.EqualFold(p.curToken.Literal, "FIELDTERMINATOR") {
		p.nextToken()
		clause.FieldTerminator = p.parseExpression(LOWEST)
	}

	return clause
}

// parseFinishClause parses the FINISH clause (Cypher 25).
func (p *Parser) parseFinishClause() *ast.FinishClause {
	clause := &ast.FinishClause{Token: p.curToken}
	p.nextToken() // consume FINISH
	return clause
}

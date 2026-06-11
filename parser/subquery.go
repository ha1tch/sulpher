// CALL subquery block miniparser for sulpher.
//
// Neo4j 5 introduced CALL {} as a first-class clause distinct from the
// CALL procedureName(…) procedure invocation. This file owns all parsing
// for the block subquery form.
//
// Supported forms:
//
//	CALL (var1, var2) { query }
//	CALL (var1, var2) { query } IN TRANSACTIONS
//	CALL (var1, var2) { query } IN TRANSACTIONS OF n ROWS
//	CALL (var1, var2) { query } IN n CONCURRENT TRANSACTIONS
//	CALL (var1, var2) { query } IN n TRANSACTIONS          -- alias
//
// The deprecated importing-WITH form (Neo4j 4.x style) is also accepted:
//
//	CALL { WITH var1 … }
//
// Detection: in parseClause(), when CALL is followed by ( or { (not an
// identifier), this parser is called instead of parseCallClause().
package parser

import (
	"github.com/ha1tch/sulpher/ast"
	"github.com/ha1tch/sulpher/token"
)

// isCallSubquery returns true when the current CALL token introduces a
// subquery block rather than a procedure invocation.
//
// Procedure call: CALL qualifiedName(…)
// Subquery block: CALL { … }  or  CALL (var, …) { … }
//
// The disambiguation rule: if the token after CALL is { it is always a
// subquery. If the token after CALL is (, we look at what follows the
// matching ): a { means subquery; anything else means procedure call.
// We use peekToken to handle the simple { case, and a two-step lookahead
// for the ()-prefixed form.
func (p *Parser) isCallSubquery() bool {
	if p.peekTokenIs(token.LBRACE) {
		return true
	}
	// CALL ( … ) { … } — the ( introduces the scope clause, not arg list.
	// We can't look past the ) without consuming tokens, so we use a
	// heuristic: if peekToken is ( AND peekPeekToken is an identifier or ),
	// we check whether this could be a scope clause.
	// Conservative approach: treat CALL ( as subquery only when the next
	// token after ( is an identifier followed eventually by ) {.
	// For now use the simple two-token signal: peek is ( and peekPeek is
	// IDENT or RPAREN (empty scope clause).
	if p.peekTokenIs(token.LPAREN) {
		return p.peekPeekTokenIs(token.IDENT) || p.peekPeekTokenIs(token.RPAREN)
	}
	return false
}

// parseCallSubquery parses a CALL { } or CALL (vars) { } subquery clause.
// Called from parseClause() after isCallSubquery() returns true.
func (p *Parser) parseCallSubquery() *ast.CallSubquery {
	clause := &ast.CallSubquery{Token: p.curToken}
	p.nextToken() // consume CALL

	// Optional scope clause: (var1, var2, …)
	if p.curTokenIs(token.LPAREN) {
		p.nextToken() // consume (
		for !p.curTokenIs(token.RPAREN) && !p.curTokenIs(token.EOF) {
			if p.isIdentToken() {
				clause.ImportVars = append(clause.ImportVars, p.parseIdentifierNode())
			}
			if p.curTokenIs(token.COMMA) {
				p.nextToken()
			}
		}
		p.expect(token.RPAREN)
	}

	// Body: { query }
	p.expect(token.LBRACE)
	clause.Body = p.parseSubqueryBody()
	p.expect(token.RBRACE)

	// Optional IN TRANSACTIONS / IN n CONCURRENT TRANSACTIONS
	if p.curTokenIs(token.IN) {
		p.nextToken() // consume IN
		clause.InTransactions = true

		// IN n TRANSACTIONS  or  IN n CONCURRENT TRANSACTIONS
		if p.curTokenIs(token.INT) || p.curTokenIs(token.PARAMETER) {
			clause.BatchSize = p.parseExpression(LOWEST)
		}

		// CONCURRENT keyword (optional)
		if p.curTokenIs(token.CONCURRENT) {
			clause.Concurrent = true
			p.nextToken() // consume CONCURRENT
		}

		// TRANSACTIONS keyword
		if p.curTokenIs(token.TRANSACTIONS) {
			p.nextToken() // consume TRANSACTIONS
		}

		// OF n ROWS (optional batch size alternative position)
		if p.curTokenIs(token.OF) {
			p.nextToken() // consume OF
			clause.BatchSize = p.parseExpression(LOWEST)
			if p.curTokenIs(token.ROWS) {
				p.nextToken() // consume ROWS
			}
		}

		// ON ERROR … (error handling policy — consume to end of clause)
		if p.curTokenIs(token.ON) {
			p.nextToken() // consume ON
			p.skipToNextClause()
		}
	}

	return clause
}

// parseSubqueryBody parses the clause sequence inside a CALL { … } body.
// It shares parseSingleQuery() but stops at } rather than UNION/EOF.
func (p *Parser) parseSubqueryBody() *ast.SingleQuery {
	sq := &ast.SingleQuery{}
	for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		clause := p.parseClause()
		if clause != nil {
			sq.Clauses = append(sq.Clauses, clause)
		} else {
			// Skip unrecognised token to avoid infinite loops.
			if !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
				p.nextToken()
			}
		}
	}
	return sq
}

// skipToNextClause advances past tokens until a clause-starting keyword or
// EOF is reached. Used to gracefully skip unsupported sub-options like
// ON ERROR RETRY THEN CONTINUE.
func (p *Parser) skipToNextClause() {
	for !p.isClauseStart() && !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		p.nextToken()
	}
}

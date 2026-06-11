// Graph label boolean expression miniparser for sulpher.
//
// Neo4j 5 introduced a boolean expression grammar for label and relationship-type
// filters inside node and relationship patterns:
//
//	(n:Person&Employee)         — node must have both labels
//	(n:Person|Employee)         — node must have at least one label
//	(n:!Deleted)                — node must not have the label
//	(n:%)                       — node may have any label (wildcard)
//	(n:(Person|Employee)&!Bot)  — grouped expression
//	-[:KNOWS|LIKES]->           — simple form (already handled by pattern.go)
//	-[:(KNOWS|LIKES)&!BLOCKED]->— boolean type filter (new form)
//
// Grammar (precedence, low to high):
//
//	LabelOr   = LabelAnd  ( "|" LabelAnd  )*
//	LabelAnd  = LabelNot  ( "&" LabelNot  )*
//	LabelNot  = "!" LabelNot | LabelAtom
//	LabelAtom = LabelName | "%" | "(" LabelOr ")"
//
// This miniparser owns only the label expression itself. The surrounding colon
// and pattern brackets are consumed by the pattern miniparser (pattern.go), which
// calls parseLabelFilter() when it detects a boolean operator after the first label.
package parser

import (
	"github.com/ha1tch/sulpher/ast"
	"github.com/ha1tch/sulpher/token"
)

// parseLabelFilter parses a label boolean expression.
// Called by the pattern miniparser after the opening colon has been consumed and
// the first label atom has been read. The caller passes that first atom in so the
// miniparser can incorporate it as the leftmost term.
//
// On entry:  curToken is the token immediately after the first label name
//            (typically & | ! or a closing ] / ) / space).
// On exit:   curToken is the first token after the complete label expression.
func (p *Parser) parseLabelFilter() ast.LabelFilter {
	return p.parseLabelOr()
}

// parseLabelFilterFrom parses a complete label boolean expression starting from
// the current token position. Used when entering label filter context fresh
// (after a colon inside a pattern).
func (p *Parser) parseLabelFilterFrom() ast.LabelFilter {
	return p.parseLabelOr()
}

func (p *Parser) parseLabelOr() ast.LabelFilter {
	left := p.parseLabelAnd()
	for p.curTokenIs(token.PIPE) {
		tok := p.curToken
		p.nextToken() // consume |
		right := p.parseLabelAnd()
		left = &ast.LabelFilterOr{Token: tok, Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseLabelAnd() ast.LabelFilter {
	left := p.parseLabelNot()
	for p.curTokenIs(token.AMPERSAND) {
		tok := p.curToken
		p.nextToken() // consume &
		right := p.parseLabelNot()
		left = &ast.LabelFilterAnd{Token: tok, Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseLabelNot() ast.LabelFilter {
	if p.curTokenIs(token.BANG) {
		tok := p.curToken
		p.nextToken() // consume !
		inner := p.parseLabelNot()
		return &ast.LabelFilterNot{Token: tok, Inner: inner}
	}
	return p.parseLabelAtom()
}

func (p *Parser) parseLabelAtom() ast.LabelFilter {
	switch {
	case p.curTokenIs(token.PERCENT):
		tok := p.curToken
		p.nextToken()
		return &ast.LabelFilterWildcard{Token: tok}

	case p.curTokenIs(token.LPAREN):
		p.nextToken() // consume (
		inner := p.parseLabelOr()
		p.expect(token.RPAREN)
		return inner

	case p.isIdentToken():
		tok := p.curToken
		name := tok.Literal
		p.nextToken()
		return &ast.LabelFilterName{Token: tok, Value: name}

	default:
		p.errorf(p.curToken, "expected label name, %%, or ( in label expression, got %s",
			p.curToken.Type)
		return &ast.LabelFilterName{Token: p.curToken, Value: ""}
	}
}

// isLabelBooleanOperator returns true when the current token is one of the
// boolean operators that can follow a label name inside a pattern, signalling
// that the caller should switch from simple colon-separated label parsing to
// the full label boolean miniparser.
func (p *Parser) isLabelBooleanOperator() bool {
	return p.curTokenIs(token.AMPERSAND) ||
		p.curTokenIs(token.PIPE) ||
		p.curTokenIs(token.BANG)
}

// finishLabelFilterFrom continues parsing a label boolean expression when the
// first atom has already been parsed by the caller (typically the pattern parser,
// which read the label name before detecting a boolean operator).
//
// On entry: first is the already-parsed leftmost atom;
//           curToken is the boolean operator (& or |).
func (p *Parser) finishLabelFilterFrom(first ast.LabelFilter) ast.LabelFilter {
	// We need to inject `first` as the leftmost term and continue at the
	// OR level. Re-implement parseLabelOr/And with the seed value.
	left := p.finishLabelAndFrom(first)
	for p.curTokenIs(token.PIPE) {
		tok := p.curToken
		p.nextToken()
		right := p.parseLabelAnd()
		left = &ast.LabelFilterOr{Token: tok, Left: left, Right: right}
	}
	return left
}

func (p *Parser) finishLabelAndFrom(first ast.LabelFilter) ast.LabelFilter {
	left := first
	for p.curTokenIs(token.AMPERSAND) {
		tok := p.curToken
		p.nextToken()
		right := p.parseLabelNot()
		left = &ast.LabelFilterAnd{Token: tok, Left: left, Right: right}
	}
	return left
}

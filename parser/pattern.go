// Graph pattern miniparser for sulpher.
//
// Owns all structural graph-pattern parsing: node patterns, relationship
// patterns (directed, undirected, variable-length), path pattern parts,
// and the comma-separated pattern list. Called from clause parsers via
// parsePattern() and parsePatternPart().

package parser

import (
	"github.com/ha1tch/sulpher/ast"
	"github.com/ha1tch/sulpher/token"
)

func (p *Parser) parsePattern() *ast.Pattern {
	pat := &ast.Pattern{}
	pat.Parts = append(pat.Parts, p.parsePatternPart())
	for p.curTokenIs(token.COMMA) {
		p.nextToken()
		pat.Parts = append(pat.Parts, p.parsePatternPart())
	}
	return pat
}

func (p *Parser) parsePatternPart() *ast.PatternPart {
	part := &ast.PatternPart{}
	// Check for path variable assignment: varName = (…  or  varName = shortestPath(…
	if (p.isIdentToken()) && p.peekTokenIs(token.EQ) {
		part.Variable = p.parseIdentifierNode()
		p.nextToken() // consume '='
	}
	// Handle shortestPath / allShortestPaths as the pattern body.
	if p.curTokenIs(token.SHORTESTPATH) || p.curTokenIs(token.ALLSHORTESTPATHS) {
		sp := p.parseShortestPathExpr()
		// Wrap the inner PatternPart returned by shortestPath in this part's elements
		// so callers see a uniform PatternPart regardless of whether shortestPath was used.
		if spExpr, ok := sp.(*ast.ShortestPathExpression); ok {
			if part.Variable != nil {
				spExpr.Pattern.Variable = part.Variable
			}
			return spExpr.Pattern
		}
	}
	part.Elements = p.parsePatternElements()
	return part
}

func (p *Parser) parsePatternElements() []ast.PatternElement {
	var elements []ast.PatternElement
	if !p.curTokenIs(token.LPAREN) {
		p.errorf(p.curToken, "expected node pattern starting with '('")
		return elements
	}
	elements = append(elements, p.parseNodePattern())
	for p.curTokenIs(token.MINUS) || p.curTokenIs(token.ARROW_LEFT) {
		rel := p.parseRelationshipPattern()
		elements = append(elements, rel)
		if !p.curTokenIs(token.LPAREN) {
			p.errorf(p.curToken, "expected node pattern after relationship")
			break
		}
		elements = append(elements, p.parseNodePattern())
	}
	return elements
}

func (p *Parser) parseNodePattern() *ast.NodePattern {
	node := &ast.NodePattern{Token: p.curToken}
	p.expect(token.LPAREN) // consume '('
	if p.isIdentToken() {
		node.Variable = p.parseIdentifierNode()
	}
	// Labels: simple :Label:Label form or boolean :A&B|!C form (Neo4j 5+)
	for p.curTokenIs(token.COLON) {
		p.nextToken() // consume ':'
		if p.curTokenIs(token.LPAREN) || p.curTokenIs(token.BANG) || p.curTokenIs(token.PERCENT) {
			// Boolean label expression starting with (, !, or %
			node.LabelFilter = p.parseLabelFilterFrom()
			break
		} else if p.isIdentToken() {
			name := p.parseIdentifierNode()
			if p.isLabelBooleanOperator() {
				// Seen first label, now a boolean operator — switch to label miniparser
				first := &ast.LabelFilterName{Token: name.Token, Value: name.Value}
				node.LabelFilter = p.finishLabelFilterFrom(first)
				break
			}
			node.Labels = append(node.Labels, name)
		}
	}
	if p.curTokenIs(token.LBRACE) {
		node.Properties = p.parseMapLiteral()
	}
	// Inline WHERE predicate inside node pattern: (n:Person WHERE n.age > 18)
	// Added to openCypher in a late revision; widely supported in Neo4j 4.4+.
	if p.curTokenIs(token.WHERE) {
		p.nextToken()
		node.InlineWhere = p.parseExpression(LOWEST)
	}
	p.expect(token.RPAREN) // consume ')'
	return node
}

func (p *Parser) parseRelationshipPattern() *ast.RelationshipPattern {
	rel := &ast.RelationshipPattern{Token: p.curToken}

	if p.curTokenIs(token.ARROW_LEFT) {
		// <-[…]-
		rel.Left = true
		p.nextToken() // consume '<-'
	} else {
		// -[…]-> or -[…]-
		p.nextToken() // consume '-'
	}

	if p.curTokenIs(token.LBRACKET) {
		p.nextToken() // consume '['
		if p.isIdentToken() {
			rel.Variable = p.parseIdentifierNode()
		}
		// Relationship types: :TYPE1|TYPE2 (simple) or :(TYPE1&TYPE2)|!BLOCKED (boolean, Neo4j 5+)
		if p.curTokenIs(token.COLON) {
			p.nextToken() // consume ':'
			if p.curTokenIs(token.LPAREN) || p.curTokenIs(token.BANG) || p.curTokenIs(token.PERCENT) {
				rel.LabelFilter = p.parseLabelFilterFrom()
			} else if p.isIdentToken() {
				first := p.parseIdentifierNode()
				if p.isLabelBooleanOperator() {
					firstFilter := &ast.LabelFilterName{Token: first.Token, Value: first.Value}
					rel.LabelFilter = p.finishLabelFilterFrom(firstFilter)
				} else {
					// Simple form: collect further types via | separator
					rel.RelTypes = append(rel.RelTypes, first)
					for p.curTokenIs(token.PIPE) {
						p.nextToken()
						if p.isIdentToken() {
							rel.RelTypes = append(rel.RelTypes, p.parseIdentifierNode())
						}
					}
				}
			}
		}
		// Variable length: [*], [*n], [*n..], [*..m], [*n..m]
		if p.curTokenIs(token.ASTERISK) {
			rel.HasRange = true
			p.nextToken()
			if p.curTokenIs(token.INT) {
				il := p.parseIntegerLiteralNode()
				rel.RangeMin = il
			}
			if p.curTokenIs(token.DOTDOT) {
				p.nextToken()
				if p.curTokenIs(token.INT) {
					il := p.parseIntegerLiteralNode()
					rel.RangeMax = il
				}
			}
		}
		if p.curTokenIs(token.LBRACE) {
			rel.Properties = p.parseMapLiteral()
		}
		p.expect(token.RBRACKET) // consume ']'
	}

	if p.curTokenIs(token.ARROW_RIGHT) {
		rel.Right = true
		p.nextToken() // consume '->'
	} else if p.curTokenIs(token.MINUS) {
		p.nextToken() // consume '-'  (undirected)
	}

	// Quantified path pattern: ->{2,5} or -{2,5} (Neo4j 25+)
	if p.curTokenIs(token.LBRACE) {
		p.nextToken() // consume '{'
		rel.HasQuant = true
		if p.curTokenIs(token.INT) {
			rel.QuantMin = p.parseIntegerLiteralNode()
		}
		if p.curTokenIs(token.COMMA) {
			p.nextToken()
			if p.curTokenIs(token.INT) {
				rel.QuantMax = p.parseIntegerLiteralNode()
			}
		}
		p.expect(token.RBRACE)
	}

	return rel
}

// -----------------------------------------------------------------------------
// Expression parsers (Pratt)
// -----------------------------------------------------------------------------


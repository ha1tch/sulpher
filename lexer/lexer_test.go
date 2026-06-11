package lexer_test

import (
	"testing"

	"github.com/ha1tch/sulpher/lexer"
	"github.com/ha1tch/sulpher/token"
)

type tokenExpect struct {
	expectedType    token.Type
	expectedLiteral string
}

func TestNextToken_BasicOperators(t *testing.T) {
	input := `= <> < > <= >= =~ -> <- + - * / % ^ . .. : | , ; ( ) [ ] { }`
	expected := []tokenExpect{
		{token.EQ, "="},
		{token.NEQ, "<>"},
		{token.LT, "<"},
		{token.GT, ">"},
		{token.LTE, "<="},
		{token.GTE, ">="},
		{token.TILDE_EQ, "=~"},
		{token.ARROW_RIGHT, "->"},
		{token.ARROW_LEFT, "<-"},
		{token.PLUS, "+"},
		{token.MINUS, "-"},
		{token.ASTERISK, "*"},
		{token.SLASH, "/"},
		{token.PERCENT, "%"},
		{token.CARET, "^"},
		{token.DOT, "."},
		{token.DOTDOT, ".."},
		{token.COLON, ":"},
		{token.PIPE, "|"},
		{token.COMMA, ","},
		{token.SEMICOLON, ";"},
		{token.LPAREN, "("},
		{token.RPAREN, ")"},
		{token.LBRACKET, "["},
		{token.RBRACKET, "]"},
		{token.LBRACE, "{"},
		{token.RBRACE, "}"},
		{token.EOF, ""},
	}
	runTokenTest(t, input, expected)
}

func TestNextToken_Keywords(t *testing.T) {
	input := `MATCH OPTIONAL WITH UNWIND CALL YIELD CREATE MERGE SET DELETE DETACH REMOVE FOREACH RETURN ORDER BY SKIP LIMIT DISTINCT AS UNION ALL WHERE AND OR XOR NOT IN IS`
	expected := []tokenExpect{
		{token.MATCH, "MATCH"},
		{token.OPTIONAL, "OPTIONAL"},
		{token.WITH, "WITH"},
		{token.UNWIND, "UNWIND"},
		{token.CALL, "CALL"},
		{token.YIELD, "YIELD"},
		{token.CREATE, "CREATE"},
		{token.MERGE, "MERGE"},
		{token.SET, "SET"},
		{token.DELETE, "DELETE"},
		{token.DETACH, "DETACH"},
		{token.REMOVE, "REMOVE"},
		{token.FOREACH, "FOREACH"},
		{token.RETURN, "RETURN"},
		{token.ORDER, "ORDER"},
		{token.BY, "BY"},
		{token.SKIP, "SKIP"},
		{token.LIMIT, "LIMIT"},
		{token.DISTINCT, "DISTINCT"},
		{token.AS, "AS"},
		{token.UNION, "UNION"},
		{token.ALL, "ALL"},
		{token.WHERE, "WHERE"},
		{token.AND, "AND"},
		{token.OR, "OR"},
		{token.XOR, "XOR"},
		{token.NOT, "NOT"},
		{token.IN, "IN"},
		{token.IS, "IS"},
		{token.EOF, ""},
	}
	runTokenTest(t, input, expected)
}

func TestNextToken_Literals(t *testing.T) {
	input := `42 3.14 1.5e10 'hello' "world" true false null $param`
	expected := []tokenExpect{
		{token.INT, "42"},
		{token.FLOAT, "3.14"},
		{token.FLOAT, "1.5e10"},
		{token.STRING, "'hello'"},
		{token.STRING, `"world"`},
		{token.TRUE, "true"},
		{token.FALSE, "false"},
		{token.NULL, "null"},
		{token.PARAMETER, "$param"},
		{token.EOF, ""},
	}
	runTokenTest(t, input, expected)
}

func TestNextToken_BacktickIdent(t *testing.T) {
	input := "`My Label` `has spaces`"
	expected := []tokenExpect{
		{token.BACKTICK_IDENT, "My Label"},
		{token.BACKTICK_IDENT, "has spaces"},
		{token.EOF, ""},
	}
	runTokenTest(t, input, expected)
}

func TestNextToken_LineComment(t *testing.T) {
	tokens := lexer.Tokenize("// this is a comment\nMATCH")
	found := false
	for _, tok := range tokens {
		if tok.Type == token.COMMENT {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected COMMENT token to be emitted for line comment")
	}
}

func TestNextToken_BlockComment(t *testing.T) {
	tokens := lexer.Tokenize("/* block */ MATCH")
	found := false
	for _, tok := range tokens {
		if tok.Type == token.COMMENT {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected COMMENT token to be emitted for block comment")
	}
}

func TestNextToken_CaseInsensitiveKeywords(t *testing.T) {
	input := `match return where`
	expected := []tokenExpect{
		{token.MATCH, "match"},
		{token.RETURN, "return"},
		{token.WHERE, "where"},
		{token.EOF, ""},
	}
	runTokenTest(t, input, expected)
}

func TestNextToken_LineNumbers(t *testing.T) {
	input := "MATCH\n(n)\nRETURN n"
	tokens := lexer.Tokenize(input)
	for _, tok := range tokens {
		if tok.Type == token.RETURN && tok.Line != 3 {
			t.Errorf("expected RETURN on line 3, got line %d", tok.Line)
		}
	}
}

func runTokenTest(t *testing.T, input string, expected []tokenExpect) {
	t.Helper()
	l := lexer.New(input)
	for i, exp := range expected {
		tok := l.NextToken()
		if tok.Type != exp.expectedType {
			t.Errorf("[%d] token type wrong: expected %s, got %s (literal=%q)",
				i, exp.expectedType.String(), tok.Type.String(), tok.Literal)
		}
		if exp.expectedLiteral != "" && tok.Literal != exp.expectedLiteral {
			t.Errorf("[%d] token literal wrong: expected %q, got %q",
				i, exp.expectedLiteral, tok.Literal)
		}
	}
}

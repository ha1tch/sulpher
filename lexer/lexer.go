// Package lexer implements a lexical scanner for Cypher.
//
// Cypher introduces several lexical elements absent from SQL-family languages:
//
//   - Backtick-quoted identifiers: `My Identifier`
//   - Parameter syntax: $name or the legacy {name} form
//   - Relationship arrow tokens: -> and <-
//   - Variable-length range syntax inside relationship patterns: [*1..3]
//   - The regex-match operator: =~
//
// The lexer is a standard one-character-lookahead scanner built on the same
// structure as the tsqlparser lexer: a Lexer struct with position/readPosition
// and a rune-at-a-time readChar/peekChar API.
package lexer

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ha1tch/sulpher/token"
)

// Lexer holds the scanning state for a single Cypher input string.
type Lexer struct {
	input        string
	position     int  // byte offset of the current rune (l.ch)
	readPosition int  // byte offset of the next rune to read
	ch           rune // current rune under examination
	line         int
	column       int
}

// New creates a new Lexer for the given input string and primes the first character.
func New(input string) *Lexer {
	l := &Lexer{
		input:  input,
		line:   1,
		column: 0,
	}
	l.readChar()
	return l
}

// Tokenize returns all tokens produced by scanning input, including EOF.
func Tokenize(input string) []token.Token {
	l := New(input)
	var tokens []token.Token
	for {
		tok := l.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == token.EOF {
			break
		}
	}
	return tokens
}

// readChar advances to the next rune, updating position bookkeeping.
func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
		l.position = l.readPosition
	} else {
		r, size := utf8.DecodeRuneInString(l.input[l.readPosition:])
		l.ch = r
		l.position = l.readPosition
		l.readPosition += size
	}
	l.column++
	if l.ch == '\n' {
		l.line++
		l.column = 0
	}
}

// peekChar returns the rune that follows the current position, without advancing.
func (l *Lexer) peekChar() rune {
	if l.readPosition >= len(l.input) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.readPosition:])
	return r
}

// NextToken returns the next token from the input stream.
func (l *Lexer) NextToken() token.Token {
	var tok token.Token

	l.skipWhitespace()

	tok.Line = l.line
	tok.Column = l.column

	switch l.ch {
	case 0:
		tok = l.newToken(token.EOF, "")

	case '/':
		if l.peekChar() == '/' {
			tok.Type = token.COMMENT
			tok.Literal = l.readLineComment()
			return tok
		} else if l.peekChar() == '*' {
			tok.Type = token.COMMENT
			tok.Literal = l.readBlockComment()
			return tok
		}
		tok = l.newToken(token.SLASH, "/")

	case '+':
		tok = l.newToken(token.PLUS, "+")

	case '-':
		// Relationship arrows: -> must be distinguished from the subtraction
		// operator. We emit ARROW_RIGHT only for '->' and leave bare '-'
		// ambiguous (MINUS / DASH — resolved by the parser based on context).
		if l.peekChar() == '>' {
			l.readChar()
			tok = l.newToken(token.ARROW_RIGHT, "->")
		} else {
			tok = l.newToken(token.MINUS, "-")
		}

	case '*':
		tok = l.newToken(token.ASTERISK, "*")

	case '%':
		tok = l.newToken(token.PERCENT, "%")

	case '^':
		tok = l.newToken(token.CARET, "^")

	case '=':
		if l.peekChar() == '~' {
			l.readChar()
			tok = l.newToken(token.TILDE_EQ, "=~")
		} else {
			tok = l.newToken(token.EQ, "=")
		}

	case '<':
		switch l.peekChar() {
		case '>':
			l.readChar()
			tok = l.newToken(token.NEQ, "<>")
		case '=':
			l.readChar()
			tok = l.newToken(token.LTE, "<=")
		case '-':
			// ARROW_LEFT: <- (could also be a LT followed by subtraction,
			// but within a relationship pattern context the parser uses this).
			l.readChar()
			tok = l.newToken(token.ARROW_LEFT, "<-")
		default:
			tok = l.newToken(token.LT, "<")
		}

	case '>':
		if l.peekChar() == '=' {
			l.readChar()
			tok = l.newToken(token.GTE, ">=")
		} else {
			tok = l.newToken(token.GT, ">")
		}

	case ',':
		tok = l.newToken(token.COMMA, ",")

	case ';':
		tok = l.newToken(token.SEMICOLON, ";")

	case '(':
		tok = l.newToken(token.LPAREN, "(")

	case ')':
		tok = l.newToken(token.RPAREN, ")")

	case '[':
		tok = l.newToken(token.LBRACKET, "[")

	case ']':
		tok = l.newToken(token.RBRACKET, "]")

	case '{':
		tok = l.newToken(token.LBRACE, "{")

	case '}':
		tok = l.newToken(token.RBRACE, "}")

	case '.':
		if l.peekChar() == '.' {
			l.readChar()
			tok = l.newToken(token.DOTDOT, "..")
		} else {
			tok = l.newToken(token.DOT, ".")
		}

	case ':':
		tok = l.newToken(token.COLON, ":")

	case '&':
		tok = l.newToken(token.AMPERSAND, "&")

	case '!':
		if l.peekChar() == '=' {
			l.readChar()
			tok = l.newToken(token.NEQ, "!=")
		} else {
			tok = l.newToken(token.BANG, "!")
		}

	case '|':
		if l.peekChar() == '|' {
			l.readChar()
			tok = l.newToken(token.CONCAT_OP, "||")
		} else {
			tok = l.newToken(token.PIPE, "|")
		}

	case '$':
		// Parameter: $name
		l.readChar()
		if isIdentStart(l.ch) {
			name := l.readIdentifier()
			tok.Type = token.PARAMETER
			tok.Literal = "$" + name
		} else {
			tok = l.newToken(token.ILLEGAL, "$")
		}
		return tok

	case '\'', '"':
		tok.Type = token.STRING
		tok.Literal = l.readString(l.ch)
		return tok

	case '`':
		// Backtick-quoted identifier
		tok.Type = token.BACKTICK_IDENT
		tok.Literal = l.readBacktickIdent()
		return tok

	default:
		if isDigit(l.ch) {
			return l.readNumber()
		}
		if isIdentStart(l.ch) {
			return l.readKeywordOrIdent()
		}
		tok = l.newToken(token.ILLEGAL, string(l.ch))
	}

	l.readChar()
	return tok
}

// -----------------------------------------------------------------------------
// Readers
// -----------------------------------------------------------------------------

func (l *Lexer) readLineComment() string {
	// consume the second '/'
	l.readChar()
	var sb strings.Builder
	sb.WriteString("//")
	for l.ch != '\n' && l.ch != 0 {
		sb.WriteRune(l.ch)
		l.readChar()
	}
	return sb.String()
}

func (l *Lexer) readBlockComment() string {
	// consume the '*' after the opening '/'
	l.readChar()
	var sb strings.Builder
	sb.WriteString("/*")
	for {
		if l.ch == 0 {
			break
		}
		if l.ch == '*' && l.peekChar() == '/' {
			sb.WriteString("*/")
			l.readChar() // consume '*'
			l.readChar() // consume '/'
			break
		}
		sb.WriteRune(l.ch)
		l.readChar()
	}
	return sb.String()
}

func (l *Lexer) readString(quote rune) string {
	var sb strings.Builder
	sb.WriteRune(quote)
	l.readChar() // skip opening quote
	for {
		if l.ch == 0 || l.ch == '\n' {
			break
		}
		if l.ch == '\\' {
			sb.WriteRune(l.ch)
			l.readChar()
			sb.WriteRune(l.ch)
			l.readChar()
			continue
		}
		if l.ch == quote {
			sb.WriteRune(l.ch)
			l.readChar() // consume closing quote
			break
		}
		sb.WriteRune(l.ch)
		l.readChar()
	}
	return sb.String()
}

func (l *Lexer) readBacktickIdent() string {
	var sb strings.Builder
	l.readChar() // skip opening backtick
	for l.ch != '`' && l.ch != 0 {
		sb.WriteRune(l.ch)
		l.readChar()
	}
	l.readChar() // skip closing backtick
	return sb.String()
}

func (l *Lexer) readNumber() token.Token {
	tok := token.Token{Line: l.line, Column: l.column}
	var sb strings.Builder
	isFloat := false

	// Hex: 0x… or 0X…
	if l.ch == '0' && (l.peekChar() == 'x' || l.peekChar() == 'X') {
		sb.WriteRune(l.ch)
		l.readChar() // consume '0'
		sb.WriteRune(l.ch)
		l.readChar() // consume 'x'
		for isHexDigit(l.ch) {
			sb.WriteRune(l.ch)
			l.readChar()
		}
		tok.Type = token.INT
		tok.Literal = sb.String()
		return tok
	}

	// Octal: 0o… or 0O…
	if l.ch == '0' && (l.peekChar() == 'o' || l.peekChar() == 'O') {
		sb.WriteRune(l.ch)
		l.readChar() // consume '0'
		sb.WriteRune(l.ch)
		l.readChar() // consume 'o'
		for isOctalDigit(l.ch) {
			sb.WriteRune(l.ch)
			l.readChar()
		}
		tok.Type = token.INT
		tok.Literal = sb.String()
		return tok
	}

	for isDigit(l.ch) {
		sb.WriteRune(l.ch)
		l.readChar()
	}
	if l.ch == '.' && isDigit(l.peekChar()) {
		isFloat = true
		sb.WriteRune(l.ch)
		l.readChar()
		for isDigit(l.ch) {
			sb.WriteRune(l.ch)
			l.readChar()
		}
	}
	// Scientific notation: 1.5e10, 2E-3
	if l.ch == 'e' || l.ch == 'E' {
		isFloat = true
		sb.WriteRune(l.ch)
		l.readChar()
		if l.ch == '+' || l.ch == '-' {
			sb.WriteRune(l.ch)
			l.readChar()
		}
		for isDigit(l.ch) {
			sb.WriteRune(l.ch)
			l.readChar()
		}
	}

	tok.Literal = sb.String()
	if isFloat {
		tok.Type = token.FLOAT
	} else {
		tok.Type = token.INT
	}
	return tok
}

func (l *Lexer) readIdentifier() string {
	var sb strings.Builder
	for isIdentPart(l.ch) {
		sb.WriteRune(l.ch)
		l.readChar()
	}
	return sb.String()
}

func (l *Lexer) readKeywordOrIdent() token.Token {
	tok := token.Token{Line: l.line, Column: l.column}
	ident := l.readIdentifier()
	tok.Literal = ident
	tok.Type = token.LookupIdent(ident)
	return tok
}

// -----------------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------------

func (l *Lexer) newToken(t token.Type, literal string) token.Token {
	return token.Token{Type: t, Literal: literal, Line: l.line, Column: l.column}
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

func isIdentStart(ch rune) bool {
	return ch == '_' || unicode.IsLetter(ch)
}

func isIdentPart(ch rune) bool {
	return ch == '_' || unicode.IsLetter(ch) || unicode.IsDigit(ch)
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

func isHexDigit(ch rune) bool {
	return (ch >= '0' && ch <= '9') ||
		(ch >= 'a' && ch <= 'f') ||
		(ch >= 'A' && ch <= 'F')
}

func isOctalDigit(ch rune) bool {
	return ch >= '0' && ch <= '7'
}

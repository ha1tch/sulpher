// Package token defines constants representing the lexical tokens of Cypher.
//
// Cypher is a declarative graph query language used primarily by Neo4j and
// the openCypher project. This package provides token types for the full
// openCypher 9 specification, covering clauses, expressions, operators,
// literals, and structural punctuation specific to graph patterns.
package token

// Type represents the type of a lexical token.
type Type int

const (
	// Special tokens
	ILLEGAL Type = iota
	EOF
	COMMENT // // line comment  or  /* block comment */

	// Identifiers and literals
	IDENT      // identifier, label, property key
	INT        // 42
	FLOAT      // 3.14
	STRING     // 'hello' or "hello"
	TRUE       // true
	FALSE      // false
	NULL       // null
	PARAMETER  // $param or {param}

	// Operators — arithmetic
	PLUS      // +
	MINUS     // -
	ASTERISK  // *
	SLASH     // /
	PERCENT   // %
	CARET     // ^ (exponentiation)

	// Operators — comparison
	EQ   // =
	NEQ  // <>
	LT   // <
	GT   // >
	LTE  // <=
	GTE  // >=

	// Operators — string / list
	CONCAT     // + (overloaded; context-resolved in parser)
	CONCAT_OP  // || (GQL string concatenation)
	TILDE_EQ   // =~ (regex match)

	// Operators — logical (also appear as keywords, handled via LookupIdent)
	// AND, OR, XOR, NOT are emitted as keyword tokens.

	// Delimiters
	COMMA         // ,
	SEMICOLON     // ;
	LPAREN        // (
	RPAREN        // )
	LBRACKET      // [
	RBRACKET      // ]
	LBRACE        // {
	RBRACE        // }
	DOT           // .
	DOTDOT        // ..   (range in relationship patterns)
	COLON         // :    (label / type separator)
	PIPE          // |    (alternative relationship types)
	AMPERSAND     // &    (label boolean AND)
	BANG          // !    (label boolean NOT)
	ARROW_RIGHT   // ->   (directed relationship, right)
	ARROW_LEFT    // <-   (directed relationship, left)
	DASH          // -    (undirected / relationship body, same rune as MINUS — resolved by lexer context)
	BACKTICK_IDENT // `escaped identifier`

	keyword_beg

	// -------------------------------------------------------------------------
	// Reading clauses
	// -------------------------------------------------------------------------
	MATCH
	OPTIONAL
	WITH
	UNWIND
	CALL        // procedure call
	YIELD       // CALL ... YIELD

	// -------------------------------------------------------------------------
	// Writing clauses
	// -------------------------------------------------------------------------
	CREATE
	MERGE
	SET
	DELETE
	DETACH
	REMOVE
	FOREACH

	// -------------------------------------------------------------------------
	// Projection / modifiers
	// -------------------------------------------------------------------------
	RETURN
	ORDER
	BY
	SKIP
	LIMIT
	DISTINCT
	AS
	ASCENDING
	ASC
	DESCENDING
	DESC

	// -------------------------------------------------------------------------
	// Subquery / composite
	// -------------------------------------------------------------------------
	UNION
	ALL
	EXISTS   // EXISTS { ... } subquery pattern

	// -------------------------------------------------------------------------
	// Predicates / conditions
	// -------------------------------------------------------------------------
	WHERE
	AND
	OR
	XOR
	NOT
	IN
	IS
	STARTS
	ENDS
	CONTAINS
	CASE
	WHEN
	THEN
	ELSE
	END

	// -------------------------------------------------------------------------
	// Path functions / quantifiers
	// -------------------------------------------------------------------------
	SHORTESTPATH
	ALLSHORTESTPATHS
	ANY       // list/path quantifier
	NONE      // list/path quantifier
	SINGLE    // list/path quantifier — list quantifier "SINGLE(x IN list WHERE ...)"
	FILTER    // deprecated but still in use: FILTER(x IN list WHERE ...)

	// -------------------------------------------------------------------------
	// Literals with keyword form
	// -------------------------------------------------------------------------
	COUNT     // COUNT(*), COUNT(DISTINCT ...)
	COLLECT   // COLLECT { } subquery expression (Neo4j 5+)

	// -------------------------------------------------------------------------
	// ON clause (used in MERGE)
	// -------------------------------------------------------------------------
	ON
	MATCH_KW  // ON MATCH SET  (the MATCH inside ON MATCH is the same token as MATCH above)

	// -------------------------------------------------------------------------
	// Load data
	// -------------------------------------------------------------------------
	LOAD
	CSV
	FROM
	HEADERS

	// -------------------------------------------------------------------------
	// Show / admin (openCypher extensions widely supported)
	// -------------------------------------------------------------------------
	SHOW
	INDEXES
	CONSTRAINTS
	PROCEDURES
	DATABASES
	DATABASE

	// -------------------------------------------------------------------------
	// Type system keywords
	// -------------------------------------------------------------------------
	BOOLEAN
	INTEGER
	FLOAT_KW  // FLOAT as a type keyword (not the literal)
	STRING_KW // STRING as a type keyword
	DATE
	TIME
	DATETIME
	LOCALDATETIME
	LOCALTIME
	DURATION
	POINT
	NODE
	RELATIONSHIP
	MAP
	LIST
	PATH
	GRAPH
	NOTHING
	ANY_KW  // ANY as a type (not the quantifier) — see openCypher type system

	// -------------------------------------------------------------------------
	// Namespace keyword
	// -------------------------------------------------------------------------
	NAMESPACE // for procedure/function qualified names: apoc.util.sleep

	// -------------------------------------------------------------------------
	// Cypher 25 clause keywords
	// -------------------------------------------------------------------------
	FINISH

	// -------------------------------------------------------------------------
	// Subquery / transaction keywords (Neo4j 5+)
	// -------------------------------------------------------------------------
	CONCURRENT    // CONCURRENT
	TRANSACTIONS  // TRANSACTIONS
	OF            // OF
	ROWS          // ROWS
	keyword_end
)

// keywords maps uppercase keyword strings to their token types.
// LookupIdent performs a case-insensitive match against this table.
var keywords = map[string]Type{
	"MATCH":            MATCH,
	"OPTIONAL":         OPTIONAL,
	"WITH":             WITH,
	"UNWIND":           UNWIND,
	"CALL":             CALL,
	"YIELD":            YIELD,
	"CREATE":           CREATE,
	"MERGE":            MERGE,
	"SET":              SET,
	"DELETE":           DELETE,
	"DETACH":           DETACH,
	"REMOVE":           REMOVE,
	"FOREACH":          FOREACH,
	"RETURN":           RETURN,
	"ORDER":            ORDER,
	"BY":               BY,
	"SKIP":             SKIP,
	"LIMIT":            LIMIT,
	"DISTINCT":         DISTINCT,
	"AS":               AS,
	"ASCENDING":        ASCENDING,
	"ASC":              ASC,
	"DESCENDING":       DESCENDING,
	"DESC":             DESC,
	"UNION":            UNION,
	"ALL":              ALL,
	"EXISTS":           EXISTS,
	"WHERE":            WHERE,
	"AND":              AND,
	"OR":               OR,
	"XOR":              XOR,
	"NOT":              NOT,
	"IN":               IN,
	"IS":               IS,
	"STARTS":           STARTS,
	"ENDS":             ENDS,
	"CONTAINS":         CONTAINS,
	"CASE":             CASE,
	"WHEN":             WHEN,
	"THEN":             THEN,
	"ELSE":             ELSE,
	"END":              END,
	"SHORTESTPATH":     SHORTESTPATH,
	"ALLSHORTESTPATHS": ALLSHORTESTPATHS,
	"ANY":              ANY,
	"NONE":             NONE,
	"SINGLE":           SINGLE,
	"FILTER":           FILTER,
	"COUNT":            COUNT,
	"COLLECT":          COLLECT,
	"ON":               ON,
	"LOAD":             LOAD,
	"CSV":              CSV,
	"FROM":             FROM,
	"HEADERS":          HEADERS,
	"SHOW":             SHOW,
	"INDEXES":          INDEXES,
	"CONSTRAINTS":      CONSTRAINTS,
	"PROCEDURES":       PROCEDURES,
	"DATABASES":        DATABASES,
	"DATABASE":         DATABASE,
	"BOOLEAN":          BOOLEAN,
	"INTEGER":          INTEGER,
	"FLOAT":            FLOAT_KW,
	"STRING":           STRING_KW,
	"DATE":             DATE,
	"TIME":             TIME,
	"DATETIME":         DATETIME,
	"LOCALDATETIME":    LOCALDATETIME,
	"LOCALTIME":        LOCALTIME,
	"DURATION":         DURATION,
	"POINT":            POINT,
	"NODE":             NODE,
	"RELATIONSHIP":     RELATIONSHIP,
	"MAP":              MAP,
	"LIST":             LIST,
	"PATH":             PATH,
	"GRAPH":            GRAPH,
	"NOTHING":          NOTHING,
	"NULL":             NULL,
	"TRUE":             TRUE,
	"FALSE":            FALSE,
}

// tokenNames provides human-readable names for non-keyword tokens.
var tokenNames = map[Type]string{
	ILLEGAL:        "ILLEGAL",
	EOF:            "EOF",
	COMMENT:        "COMMENT",
	IDENT:          "IDENT",
	INT:            "INT",
	FLOAT:          "FLOAT",
	STRING:         "STRING",
	TRUE:           "TRUE",
	FALSE:          "FALSE",
	NULL:           "NULL",
	PARAMETER:      "PARAMETER",
	PLUS:           "+",
	MINUS:          "-",
	ASTERISK:       "*",
	SLASH:          "/",
	PERCENT:        "%",
	CARET:          "^",
	EQ:             "=",
	NEQ:            "<>",
	LT:             "<",
	GT:             ">",
	LTE:            "<=",
	GTE:            ">=",
	TILDE_EQ:       "=~",
	COMMA:          ",",
	SEMICOLON:      ";",
	LPAREN:         "(",
	RPAREN:         ")",
	LBRACKET:       "[",
	RBRACKET:       "]",
	LBRACE:         "{",
	RBRACE:         "}",
	DOT:            ".",
	DOTDOT:         "..",
	COLON:          ":",
	PIPE:           "|",
	AMPERSAND:      "&",
	BANG:           "!",
	ARROW_RIGHT:    "->",
	ARROW_LEFT:     "<-",
	DASH:           "-",
	BACKTICK_IDENT: "BACKTICK_IDENT",
}

// String returns the human-readable name of this token type.
func (t Type) String() string {
	if name, ok := tokenNames[t]; ok {
		return name
	}
	for kw, typ := range keywords {
		if typ == t {
			return kw
		}
	}
	return "UNKNOWN"
}

// LookupIdent performs a case-insensitive keyword lookup.
// Returns IDENT if the string is not a Cypher keyword.
func LookupIdent(ident string) Type {
	upper := toUpper(ident)
	if tok, ok := keywords[upper]; ok {
		return tok
	}
	return IDENT
}

// IsKeyword returns true when the token type is a reserved keyword.
func (t Type) IsKeyword() bool {
	return t > keyword_beg && t < keyword_end
}

// toUpper converts a string to uppercase without importing strings,
// keeping the token package dependency-free.
func toUpper(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c -= 32
		}
		b[i] = c
	}
	return string(b)
}

// Token represents a lexical token with source-position information.
type Token struct {
	Type    Type
	Literal string
	Line    int
	Column  int
}

// Position represents an absolute offset plus line/column in source text.
type Position struct {
	Line   int
	Column int
	Offset int
}

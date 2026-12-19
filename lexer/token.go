package lexer

type TokenType int

const (
	ILLEGAL TokenType = iota
	EOF
	NEWLINE

	IDENTIFIER
	STRING
	NUMBER

	// Palabras reservadas
	METADATA
	DECLARATIVE

	ASSIGN

	// Delimitadores
	COLON    // :
	DOT      // .
	LPAREN   // (
	RPAREN   // )
	LBRACE   // {
	RBRACE   // }
	LBRACKET // [
	RBRACKET // ]
)

type Token struct {
	Type   TokenType
	Value  string
	Line   int
	Column int
}

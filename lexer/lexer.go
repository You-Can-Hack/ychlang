package lexer

import (
	"fmt"
	"unicode"
)

type Lexer struct {
	input  []rune
	pos    int
	line   int
	column int
}

func New(source string) *Lexer {
	return &Lexer{
		input:  []rune(source),
		line:   1,
		column: 1,
	}
}

func (l *Lexer) current() rune {
	if l.pos >= len(l.input) {
		return 0
	}

	return l.input[l.pos]
}

func (l *Lexer) advance() rune {
	ch := l.current()
	if ch == 0 {
		return 0
	}

	l.pos++

	if ch == '\n' {
		l.line++
		l.column = 1
	} else {
		l.column++
	}

	return ch
}

func (l *Lexer) NextToken() (Token, error) {
	for l.current() == ' ' || l.current() == '\t' ||
		l.current() == '\r' {
		l.advance()
	}

	line := l.line
	column := l.column
	ch := l.current()

	switch {
	case ch == 0:
		return Token{Type: EOF, Line: line, Column: column}, nil

	case ch == '\n':
		l.advance()
		return Token{Type: NEWLINE, Value: "\\n", Line: line, Column: column}, nil

	case ch == '#':
		for l.current() != 0 && l.current() != '\n' {
			l.advance()
		}
		return l.NextToken()

	case ch == '"':
		return l.readString(line, column)

	case unicode.IsLetter(ch) || ch == '_':
		return l.readIdentifier(line, column)

	case unicode.IsDigit(ch):
		return l.readNumber(line, column)

	case ch == '=':
		l.advance()
		return Token{Type: ASSIGN, Value: "=", Line: line, Column: column}, nil

	case ch == ':':
		l.advance()
		return Token{Type: COLON, Value: ":", Line: line, Column: column}, nil

	case ch == '.':
		l.advance()
		return Token{Type: DOT, Value: ".", Line: line, Column: column}, nil

	case ch == '(':
		l.advance()
		return Token{Type: LPAREN, Value: "(", Line: line, Column: column}, nil

	case ch == ')':
		l.advance()
		return Token{Type: RPAREN, Value: ")", Line: line, Column: column}, nil

	case ch == '{':
		l.advance()
		return Token{Type: LBRACE, Value: "{", Line: line, Column: column}, nil

	case ch == '}':
		l.advance()
		return Token{Type: RBRACE, Value: "}", Line: line, Column: column}, nil

	case ch == '[':
		l.advance()
		return Token{Type: LBRACKET, Value: "[", Line: line, Column: column}, nil

	case ch == ']':
		l.advance()
		return Token{Type: RBRACKET, Value: "]", Line: line, Column: column}, nil

	default:
		l.advance()
		return Token{Type: ILLEGAL, Value: string(ch), Line: line, Column: column},
			fmt.Errorf("caracter no reconocido %q en line %d, column %d", ch, line, column)
	}
}

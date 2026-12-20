package lexer

import (
	"fmt"
	"unicode"
)

type Lexer struct {
	Input  []rune
	Pos    int
	Column int
	Line   int
}

func (l *Lexer) current() rune {
	if l.Pos >= len(l.Input) {
		return 0
	}
	return l.Input[l.Pos]
}

func (l *Lexer) advance() rune {
	ch := l.current()
	if ch == 0 {
		return 0
	}

	l.Pos++

	if ch == '\n' {
		l.Line++
		l.Column = 1
	} else {
		l.Column++
	}

	return ch
}

func (l *Lexer) NextToken() (Token, error) {
	for l.current() == ' ' || l.current() == '\t' ||
		l.current() == '\r' {
		l.advance()
	}

	line := l.Line
	column := l.Column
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

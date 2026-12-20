package lexer

import (
	"fmt"
	"strings"
	"unicode"
)

func (l *Lexer) readIdentifier(line, column int) (Token, error) {
	start := l.Pos

	for {
		ch := l.current()

		if !unicode.IsLetter(ch) &&
			!unicode.IsDigit(ch) &&
			ch != '_' && ch != '-' {
			break
		}

		l.advance()
	}

	value := string(l.Input[start:l.Pos])

	tokenType := IDENTIFIER

	switch value {
	case "metadata":
		tokenType = METADATA

	case "declarative":
		tokenType = DECLARATIVE
	}

	return Token{
		Type:   tokenType,
		Value:  value,
		Line:   line,
		Column: column,
	}, nil
}

func (l *Lexer) readNumber(line, column int) (Token, error) {
	start := l.Pos

	for unicode.IsDigit(l.current()) {
		l.advance()
	}

	return Token{
		Type:   NUMBER,
		Value:  string(l.Input[start:l.Pos]),
		Line:   line,
		Column: column,
	}, nil
}

func (l *Lexer) readString(line, column int) (Token, error) {
	l.advance()

	var value strings.Builder

	for {
		ch := l.current()

		if ch == 0 || ch == '\n' {
			return Token{}, fmt.Errorf(
				"cadena sin cerrar en línea %d, columna %d", line, column,
			)
		}

		if ch == '"' {
			l.advance()
			break
		}

		if ch == '\\' {
			l.advance()

			escaped := l.current()

			switch escaped {
			case '"':
				value.WriteRune('"')

			case '\\':
				value.WriteRune('\\')

			case 'n':
				value.WriteRune('\n')

			case 't':
				value.WriteRune('\t')

			default:
				return Token{}, fmt.Errorf(
					"secuencia de escape no válida %q en línea %d, columna %d",
					escaped, l.Line, l.Column,
				)
			}
			l.advance()
			continue
		}

		value.WriteRune(l.advance())
	}

	return Token{
		Type:   STRING,
		Value:  value.String(),
		Line:   line,
		Column: column,
	}, nil
}

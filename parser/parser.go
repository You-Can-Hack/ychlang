package parser

import (
	"fmt"
	"strconv"

	"github.com/You-Can-Hack/ychlang/lexer"
)

type Parser struct {
	lexer   *lexer.Lexer
	current lexer.Token
}

func New(l *lexer.Lexer) (*Parser, error) {
	p := &Parser{
		lexer: l,
	}

	if err := p.advance(); err != nil {
		return nil, err
	}

	return p, nil
}

func (p *Parser) advance() error {
	token, err := p.lexer.NextToken()
	if err != nil {
		return err
	}

	p.current = token
	return nil
}

func (p *Parser) expect(tokenType lexer.TokenType) (lexer.Token, error) {
	if p.current.Type != tokenType {
		return lexer.Token{}, fmt.Errorf(
			"se esperaba token %d, se obtuvo %d en línea %d, columna %d",
			tokenType,
			p.current.Type,
			p.current.Line,
			p.current.Column,
		)
	}

	token := p.current

	if err := p.advance(); err != nil {
		return lexer.Token{}, err
	}

	return token, nil
}

func (p *Parser) skipNewlines() error {
	for p.current.Type == lexer.NEWLINE {
		if err := p.advance(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) expectEndOfStatement() error {
	if p.current.Type == lexer.EOF {
		return nil
	}
	if _, err := p.expect(lexer.NEWLINE); err != nil {
		return err
	}
	return p.skipNewlines()
}

func (p *Parser) expectBlockSeparator(closeToken lexer.TokenType) error {
	if p.current.Type == closeToken {
		return nil
	}
	if _, err := p.expect(lexer.NEWLINE); err != nil {
		return err
	}
	return p.skipNewlines()
}

// Parse parses a complete recipe from the token stream.
func (p *Parser) Parse() (*Recipe, error) {
	recipe := &Recipe{}

	if err := p.skipNewlines(); err != nil {
		return nil, err
	}

	for p.current.Type != lexer.EOF {
		switch p.current.Type {
		case lexer.METADATA:
			if recipe.Metadata != nil {
				return nil, fmt.Errorf(
					"bloque metadata duplicado en línea %d, columna %d",
					p.current.Line,
					p.current.Column,
				)
			}
			meta, err := p.parseMetadata()
			if err != nil {
				return nil, err
			}
			recipe.Metadata = meta

		case lexer.DECLARATIVE:
			services, err := p.parseDeclarative()
			if err != nil {
				return nil, err
			}
			recipe.Services = append(recipe.Services, services...)

		case lexer.IDENTIFIER:
			instr, err := p.parseServiceInstruction()
			if err != nil {
				return nil, err
			}
			recipe.Instructions = append(recipe.Instructions, instr)

		default:
			return nil, fmt.Errorf(
				"token inesperado %q (%d) en línea %d, columna %d",
				p.current.Value,
				p.current.Type,
				p.current.Line,
				p.current.Column,
			)
		}

		if err := p.expectEndOfStatement(); err != nil {
			return nil, err
		}
	}

	return recipe, nil
}

func (p *Parser) parseMetadata() (*Metadata, error) {
	if _, err := p.expect(lexer.METADATA); err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.LBRACE); err != nil {
		return nil, err
	}
	if err := p.skipNewlines(); err != nil {
		return nil, err
	}

	meta := &Metadata{}

	for p.current.Type != lexer.RBRACE {
		keyTok, err := p.expect(lexer.IDENTIFIER)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(lexer.COLON); err != nil {
			return nil, err
		}
		valTok, err := p.expect(lexer.STRING)
		if err != nil {
			return nil, err
		}

		switch keyTok.Value {
		case "author":
			meta.Author = valTok.Value
		case "name":
			meta.Name = valTok.Value
		default:
			return nil, fmt.Errorf(
				"propiedad desconocida en metadata %q en línea %d, columna %d",
				keyTok.Value,
				keyTok.Line,
				keyTok.Column,
			)
		}

		if err := p.expectBlockSeparator(lexer.RBRACE); err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(lexer.RBRACE); err != nil {
		return nil, err
	}

	return meta, nil
}

func (p *Parser) parseDeclarative() ([]string, error) {
	if _, err := p.expect(lexer.DECLARATIVE); err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.LBRACKET); err != nil {
		return nil, err
	}
	if err := p.skipNewlines(); err != nil {
		return nil, err
	}

	var services []string

	for p.current.Type != lexer.RBRACKET {
		serviceTok, err := p.expect(lexer.IDENTIFIER)
		if err != nil {
			return nil, err
		}
		services = append(services, serviceTok.Value)

		if err := p.expectBlockSeparator(lexer.RBRACKET); err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(lexer.RBRACKET); err != nil {
		return nil, err
	}

	return services, nil
}

func (p *Parser) parseServiceInstruction() (Instruction, error) {
	serviceTok, err := p.expect(lexer.IDENTIFIER)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.DOT); err != nil {
		return nil, err
	}
	methodTok, err := p.expect(lexer.IDENTIFIER)
	if err != nil {
		return nil, err
	}

	switch p.current.Type {
	case lexer.LPAREN:
		return p.parseCallExpression(serviceTok.Value, methodTok.Value, serviceTok.Line, serviceTok.Column)
	case lexer.LBRACE:
		return p.parseConfigBlock(serviceTok.Value, methodTok.Value, serviceTok.Line, serviceTok.Column)
	default:
		return nil, fmt.Errorf(
			"se esperaba '(' o '{' después de %s.%s en línea %d, columna %d",
			serviceTok.Value,
			methodTok.Value,
			p.current.Line,
			p.current.Column,
		)
	}
}

func (p *Parser) parseCallExpression(service, method string, line, column int) (CallExpression, error) {
	if _, err := p.expect(lexer.LPAREN); err != nil {
		return CallExpression{}, err
	}
	argTok, err := p.expect(lexer.STRING)
	if err != nil {
		return CallExpression{}, err
	}
	if _, err := p.expect(lexer.RPAREN); err != nil {
		return CallExpression{}, err
	}

	return CallExpression{
		Service:  service,
		Method:   method,
		Argument: argTok.Value,
		Line:     line,
		Column:   column,
	}, nil
}

func (p *Parser) parseConfigBlock(service, method string, line, column int) (ConfigBlock, error) {
	if method != "config" {
		return ConfigBlock{}, fmt.Errorf(
			"método de bloque desconocido %q para servicio %q en línea %d, columna %d",
			method,
			service,
			p.current.Line,
			p.current.Column,
		)
	}

	if _, err := p.expect(lexer.LBRACE); err != nil {
		return ConfigBlock{}, err
	}
	if err := p.skipNewlines(); err != nil {
		return ConfigBlock{}, err
	}

	var props []Property

	for p.current.Type != lexer.RBRACE {
		prop, err := p.parseProperty()
		if err != nil {
			return ConfigBlock{}, err
		}
		props = append(props, prop)

		if err := p.expectBlockSeparator(lexer.RBRACE); err != nil {
			return ConfigBlock{}, err
		}
	}

	if _, err := p.expect(lexer.RBRACE); err != nil {
		return ConfigBlock{}, err
	}

	return ConfigBlock{
		Service:    service,
		Properties: props,
		Line:       line,
		Column:     column,
	}, nil
}

func (p *Parser) parseProperty() (Property, error) {
	nameTok, err := p.expect(lexer.IDENTIFIER)
	if err != nil {
		return Property{}, err
	}
	if _, err := p.expect(lexer.COLON); err != nil {
		return Property{}, err
	}
	val, err := p.parseValue()
	if err != nil {
		return Property{}, err
	}

	return Property{
		Name:   nameTok.Value,
		Value:  val,
		Line:   nameTok.Line,
		Column: nameTok.Column,
	}, nil
}

func (p *Parser) parseValue() (any, error) {
	tok := p.current

	switch tok.Type {
	case lexer.STRING:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return tok.Value, nil

	case lexer.NUMBER:
		if err := p.advance(); err != nil {
			return nil, err
		}
		n, err := strconv.Atoi(tok.Value)
		if err != nil {
			return nil, fmt.Errorf(
				"número inválido %q en línea %d, columna %d: %w",
				tok.Value,
				tok.Line,
				tok.Column,
				err,
			)
		}
		return n, nil

	default:
		return nil, fmt.Errorf(
			"se esperaba un valor (string o number), se obtuvo %d en línea %d, columna %d",
			tok.Type,
			tok.Line,
			tok.Column,
		)
	}
}

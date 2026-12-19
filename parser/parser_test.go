package parser_test

import (
	"testing"

	"github.com/You-Can-Hack/ychlang/lexer"
	"github.com/You-Can-Hack/ychlang/parser"
)

func TestParserPopulatesInstructionPositions(t *testing.T) {
	source := `declarative [
    ssh
]

ssh.download("https://example.com")

ssh.config {
    port: 22
}
`

	l := lexer.New(source)
	p, err := parser.New(l)
	if err != nil {
		t.Fatalf("parser.New: %v", err)
	}
	recipe, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if len(recipe.Instructions) != 2 {
		t.Fatalf("se esperaban 2 instrucciones, se obtuvieron %d", len(recipe.Instructions))
	}

	call, ok := recipe.Instructions[0].(parser.CallExpression)
	if !ok {
		t.Fatalf("instrucción 0: se esperaba CallExpression, se obtuvo %T", recipe.Instructions[0])
	}
	if call.Line != 5 || call.Column != 1 {
		t.Errorf("CallExpression posición = (%d,%d), se esperaba (5,1)", call.Line, call.Column)
	}

	cfg, ok := recipe.Instructions[1].(parser.ConfigBlock)
	if !ok {
		t.Fatalf("instrucción 1: se esperaba ConfigBlock, se obtuvo %T", recipe.Instructions[1])
	}
	if cfg.Line != 7 || cfg.Column != 1 {
		t.Errorf("ConfigBlock posición = (%d,%d), se esperaba (7,1)", cfg.Line, cfg.Column)
	}
	if len(cfg.Properties) != 1 {
		t.Fatalf("se esperaba 1 propiedad, se obtuvieron %d", len(cfg.Properties))
	}
	if cfg.Properties[0].Line != 8 || cfg.Properties[0].Column != 5 {
		t.Errorf(
			"Property posición = (%d,%d), se esperaba (8,5)",
			cfg.Properties[0].Line,
			cfg.Properties[0].Column,
		)
	}
}

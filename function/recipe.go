package function

import (
	"fmt"
	"os"

	"github.com/You-Can-Hack/ychlang/lexer"
	"github.com/You-Can-Hack/ychlang/parser"
)

func LoadRecipe(pathfile string) (*parser.Recipe, error) {
	source, err := os.ReadFile(pathfile)
	if err != nil {
		return nil, fmt.Errorf("[Error] read recipe file: %v", err)
	}

	l := lexer.New(string(source))

	p, err := parser.New(l)
	if err != nil {
		return nil, fmt.Errorf("[Error] %v", err)
	}

	recipe, err := p.Parse()
	if err != nil {
		return nil, fmt.Errorf("[Error] %v", err)
	}

	return recipe, nil
}

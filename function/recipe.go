package function

import (
	"os"

	"github.com/you-can-hack/ychlang/lexer"
	"github.com/you-can-hack/ychlang/logger"
)

func ReadRecipe(pathfile string) (*lexer.Lexer, error) {
	content, err := os.ReadFile(pathfile)
	if err != nil {
		logger.PrintErr("read recipe file", err)
		return nil, err
	}

	l := &lexer.Lexer{
		Input:  []rune(string(content)),
		Line:   1,
		Column: 1,
	}

	return l, err
}

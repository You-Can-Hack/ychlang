package main

import (
	"fmt"
	"os"

	"github.com/You-Can-Hack/ychlang/cmd"
	"github.com/You-Can-Hack/ychlang/function"
	"github.com/You-Can-Hack/ychlang/parser"
)

// import module
func ReadRecipe(pathfile string) (*parser.Recipe, error) {
	return function.LoadRecipe(pathfile)
}

// cli
func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to execute command: %v\n", err)
		os.Exit(1)
	}
}

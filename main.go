package main

import (
	"os"

	"github.com/you-can-hack/ychlang/cmd"
	"github.com/you-can-hack/ychlang/logger"
)

func main() {
	logger.Icon()
	if err := cmd.Execute(); err != nil {
		logger.PrintErr("failed to execute command", err)
		os.Exit(1)
	}
}

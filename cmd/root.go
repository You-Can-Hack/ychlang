package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = cobra.Command{
	Use:   "recipe",
	Short: "A recipe (.ychr) language interpreter",
	Long: `Recipe is a Go-based interpreter for a declarative 
recipe (.ychr) language designed to define and execute instructions.`,

	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() error {
	return rootCmd.Execute()
}

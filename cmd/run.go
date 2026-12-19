package cmd

import "github.com/spf13/cobra"

var runCmd = cobra.Command{
	Use:   "run [file]",
	Short: "Execute a recipe file",
	Long:  "Parse and execute instructions defined in a recipe file.",

	Args: cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return nil
	},
}

func init() {
	rootCmd.AddCommand(&runCmd)
}

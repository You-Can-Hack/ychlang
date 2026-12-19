package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/You-Can-Hack/ychlang/executor"
	"github.com/You-Can-Hack/ychlang/function"
	"github.com/You-Can-Hack/ychlang/services"
	"github.com/spf13/cobra"
)

var (
	outputDir  string
	configFile string
	workers    int
	timeout    time.Duration
	dryRun     bool
)

var runCmd = &cobra.Command{
	Use:   "run [file]",
	Short: "Execute a recipe file",
	Long:  "Parse and execute instructions defined in a recipe file.",

	Args: cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		if workers < 1 {
			return fmt.Errorf("--workers debe ser al menos 1")
		}
		if timeout < 0 {
			return fmt.Errorf("--timeout no puede ser negativo")
		}

		recipe, err := function.LoadRecipe(args[0])
		if err != nil {
			return err
		}

		registry := executor.NewRegistry()
		if err := services.RegisterAll(registry); err != nil {
			return err
		}

		exec := executor.New(registry, executor.Options{
			OutputDir:  outputDir,
			ConfigFile: configFile,
			Workers:    workers,
			DryRun:     dryRun,
			Stdout:     cmd.OutOrStdout(),
			Stderr:     cmd.ErrOrStderr(),
		})

		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		if timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}

		return exec.Execute(ctx, recipe)
	},
}

func init() {
	runCmd.Flags().StringVar(&outputDir, "output-dir", ".", "Directorio de salida para descargas y configuración")
	runCmd.Flags().StringVar(&configFile, "config-file", "services.txt", "Nombre o ruta del archivo de configuración .txt (relativo a --output-dir)")
	runCmd.Flags().IntVar(&workers, "workers", 4, "Número máximo de descargas concurrentes")
	runCmd.Flags().DurationVar(&timeout, "timeout", 0, "Tiempo máximo de ejecución (0 = sin límite)")
	runCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Valida y muestra el plan sin ejecutar descargas ni escribir archivos")
	rootCmd.AddCommand(runCmd)
}

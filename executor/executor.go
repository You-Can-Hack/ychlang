package executor

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/You-Can-Hack/ychlang/parser"
)

// Options configures an Executor.
type Options struct {
	OutputDir  string
	ConfigFile string
	Workers    int
	DryRun     bool
	Stdout     io.Writer
	Stderr     io.Writer
}

// Executor validates a recipe and runs its execution phases.
type Executor struct {
	registry *Registry
	opts     Options
}

func New(registry *Registry, opts Options) *Executor {
	if opts.OutputDir == "" {
		opts.OutputDir = "."
	}
	if opts.ConfigFile == "" {
		opts.ConfigFile = "services.txt"
	}
	if opts.Workers <= 0 {
		opts.Workers = 4
	}
	if opts.Stdout == nil {
		opts.Stdout = os.Stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}

	return &Executor{
		registry: registry,
		opts:     opts,
	}
}

// Execute runs a recipe in ordered phases:
//  1. sequential validation (no external side effects)
//  2. concurrent downloads (only if all downloads succeed continues)
//  3. atomic write of the service configuration .txt
//  4. metadata printing (always last)
func (e *Executor) Execute(ctx context.Context, recipe *parser.Recipe) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if e == nil {
		return fmt.Errorf("executor nulo")
	}
	if e.registry == nil {
		return fmt.Errorf("executor sin registry")
	}
	if recipe == nil {
		return fmt.Errorf("receta nula")
	}

	outputDir, err := filepath.Abs(e.opts.OutputDir)
	if err != nil {
		return fmt.Errorf("resolver directorio de salida: %w", err)
	}
	configPath := e.opts.ConfigFile
	if !filepath.IsAbs(configPath) {
		configPath = filepath.Join(outputDir, configPath)
	}
	configPath = filepath.Clean(configPath)

	planned, err := buildPlan(recipe, e.registry, outputDir, configPath)
	if err != nil {
		return err
	}

	if e.opts.DryRun {
		e.printPlan(planned)
		return e.printMetadata(planned.metadata)
	}

	if err := e.downloadPhase(ctx, planned.downloads); err != nil {
		return err
	}
	if err := e.writeConfigPhase(planned.configs, configPath); err != nil {
		return err
	}
	return e.printMetadata(planned.metadata)
}

func (e *Executor) printPlan(planned *plan) {
	fmt.Fprintf(e.opts.Stderr, "[dry-run] %d descarga(s), %d configuración(es)\n", len(planned.downloads), len(planned.configs))
	for _, task := range planned.downloads {
		fmt.Fprintf(
			e.opts.Stderr,
			"[dry-run] %s.%s(%q) -> %s\n",
			task.request.Service,
			task.request.Method,
			task.request.Argument,
			task.request.Destination,
		)
	}
	for _, cfg := range planned.configs {
		fmt.Fprintf(e.opts.Stderr, "[dry-run] config %s (%d propiedad(es))\n", cfg.service, len(cfg.properties))
	}
}

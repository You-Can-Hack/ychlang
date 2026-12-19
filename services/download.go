package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/You-Can-Hack/ychlang/executor"
)

var sharedHTTPClient = &http.Client{}

func downloadToFile(ctx context.Context, req executor.Request) error {
	if req.Argument == "" {
		return errors.New("URL vacía")
	}
	if req.Destination == "" {
		return errors.New("destino de descarga vacío")
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, req.Argument, nil)
	if err != nil {
		return fmt.Errorf("crear petición HTTP: %w", err)
	}

	resp, err := sharedHTTPClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("descargar %s: %w", req.Argument, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("descargar %s: estado HTTP %s", req.Argument, resp.Status)
	}

	dir := filepath.Dir(req.Destination)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("crear directorio %q: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".ych-download-*.tmp")
	if err != nil {
		return fmt.Errorf("crear archivo temporal de descarga: %w", err)
	}
	tmpPath := tmp.Name()

	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	if _, err := io.Copy(tmp, resp.Body); err != nil {
		cleanup()
		return fmt.Errorf("guardar descarga de %s: %w", req.Argument, err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		cleanup()
		return fmt.Errorf("ajustar permisos de descarga: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("sincronizar descarga: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("cerrar descarga temporal: %w", err)
	}
	if err := os.Rename(tmpPath, req.Destination); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("mover descarga a %q: %w", req.Destination, err)
	}

	return nil
}

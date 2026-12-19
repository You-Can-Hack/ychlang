package executor

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/You-Can-Hack/ychlang/parser"
)

func TestValidationRejectsInvalidRecipesWithoutSideEffects(t *testing.T) {
	defaultSetup := func(t *testing.T, counter *int32) *Registry {
		t.Helper()
		registry := NewRegistry()
		registerFakeAction(t, registry, "svc", func(ctx context.Context, req Request) error {
			atomic.AddInt32(counter, 1)
			return nil
		})
		return registry
	}

	type testCase struct {
		name          string
		recipe        string
		setup         func(t *testing.T, counter *int32) *Registry
		configureOpts func(*Options)
		want          string
	}

	cases := []testCase{
		{
			name: "servicio declarado desconocido",
			recipe: `declarative [
    nope
]
`,
			setup: defaultSetup,
			want:  "no está registrado",
		},
		{
			name: "declarative duplicado",
			recipe: `declarative [
    svc
    svc
]
`,
			setup: defaultSetup,
			want:  "duplicado",
		},
		{
			name: "servicio de instrucción no declarado",
			recipe: `declarative [
    svc
]

other.download("https://example.com/x.txt")
`,
			setup: defaultSetup,
			want:  "no declarado",
		},
		{
			name: "config de servicio no declarado",
			recipe: `declarative [
    svc
]

other.config {
    port: 22
}
`,
			setup: defaultSetup,
			want:  "no declarado",
		},
		{
			name: "método no soportado",
			recipe: `declarative [
    svc
]

svc.exec("https://example.com/x.txt")
`,
			setup: defaultSetup,
			want:  "no soportado",
		},
		{
			name: "acción no registrada",
			recipe: `declarative [
    svc
]

svc.download("https://example.com/x.txt")
`,
			setup: func(t *testing.T, counter *int32) *Registry {
				t.Helper()
				registry := NewRegistry()
				registerFake(t, registry, "svc", &fakeService{
					name:    "svc",
					actions: map[string]Action{},
				})
				return registry
			},
			want: "no registrada",
		},
		{
			name: "config duplicada",
			recipe: `declarative [
    svc
]

svc.config {
    port: 22
}

svc.config {
    port: 23
}
`,
			setup: defaultSetup,
			want:  "config duplicado",
		},
		{
			name: "propiedad duplicada",
			recipe: `declarative [
    svc
]

svc.config {
    port: 22
    port: 23
}
`,
			setup: defaultSetup,
			want:  "propiedad duplicada",
		},
		{
			name: "valor con salto de línea",
			recipe: `declarative [
    svc
]

svc.config {
    script: "linea1\nlinea2"
}
`,
			setup: defaultSetup,
			want:  "saltos de línea",
		},
		{
			name: "URL con esquema inválido",
			recipe: `declarative [
    svc
]

svc.download("ftp://example.com/x.txt")
`,
			setup: defaultSetup,
			want:  "URL inválida",
		},
		{
			name: "URL vacía",
			recipe: `declarative [
    svc
]

svc.download("")
`,
			setup: defaultSetup,
			want:  "URL vacía",
		},
		{
			name: "URL sin host",
			recipe: `declarative [
    svc
]

svc.download("https:///x.txt")
`,
			setup: defaultSetup,
			want:  "URL inválida",
		},
		{
			name: "destino de descarga duplicado",
			recipe: `declarative [
    svc
]

svc.download("https://a.example/x.txt")
svc.download("https://b.example/x.txt")
`,
			setup: defaultSetup,
			want:  "destino de descarga duplicado",
		},
		{
			name: "config colisiona con descarga",
			recipe: `declarative [
    svc
]

svc.download("https://example.com/x.txt")
`,
			setup: defaultSetup,
			configureOpts: func(opts *Options) {
				opts.ConfigFile = "downloads/svc/x.txt"
			},
			want: "colisiona",
		},
		{
			name: "error de Configure",
			recipe: `declarative [
    svc
]

svc.config {
    port: 22
}
`,
			setup: func(t *testing.T, counter *int32) *Registry {
				t.Helper()
				registry := NewRegistry()
				registerFake(t, registry, "svc", &fakeService{
					name:         "svc",
					configureErr: errors.New("config mala"),
				})
				return registry
			},
			want: "config mala",
		},
		{
			name: "error de Validate",
			recipe: `declarative [
    svc
]

svc.download("https://example.com/x.txt")
`,
			setup: func(t *testing.T, counter *int32) *Registry {
				t.Helper()
				registry := NewRegistry()
				registerFake(t, registry, "svc", &fakeService{
					name:        "svc",
					validateErr: errors.New("no lista"),
					actions: map[string]Action{
						"download": func(ctx context.Context, req Request) error {
							atomic.AddInt32(counter, 1)
							return nil
						},
					},
				})
				return registry
			},
			want: "no lista",
		},
		{
			name: "nombre de servicio inconsistente",
			recipe: `declarative [
    svc
]
`,
			setup: func(t *testing.T, counter *int32) *Registry {
				t.Helper()
				registry := NewRegistry()
				registerFake(t, registry, "svc", &fakeService{name: "otro"})
				return registry
			},
			want: "devolvió nombre",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var counter int32
			registry := tc.setup(t, &counter)
			dir := t.TempDir()

			opts := Options{
				OutputDir: dir,
				Workers:   1,
				Stdout:    &bytes.Buffer{},
				Stderr:    &bytes.Buffer{},
			}
			if tc.configureOpts != nil {
				tc.configureOpts(&opts)
			}

			recipe := parseRecipe(t, tc.recipe)
			err := New(registry, opts).Execute(context.Background(), recipe)
			if err == nil {
				t.Fatalf("se esperaba error que contuviera %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, se esperaba que contuviera %q", err.Error(), tc.want)
			}
			if atomic.LoadInt32(&counter) != 0 {
				t.Errorf("no debía ejecutarse ninguna acción")
			}
			if _, statErr := os.Stat(filepath.Join(dir, "services.txt")); !os.IsNotExist(statErr) {
				t.Errorf("no debía escribirse configuración")
			}
			if _, statErr := os.Stat(filepath.Join(dir, "downloads")); !os.IsNotExist(statErr) {
				t.Errorf("no debía crearse el directorio de descargas")
			}
		})
	}
}

func TestValidationErrorIncludesLocation(t *testing.T) {
	registry := NewRegistry()
	registerFakeAction(t, registry, "svc", func(ctx context.Context, req Request) error {
		return nil
	})

	recipe := parseRecipe(t, `declarative [
    svc
]

svc.exec("https://example.com/x.txt")
`)

	err := New(registry, Options{
		OutputDir: t.TempDir(),
		Stdout:    &bytes.Buffer{},
		Stderr:    &bytes.Buffer{},
	}).Execute(context.Background(), recipe)
	if err == nil {
		t.Fatal("se esperaba error")
	}
	if !strings.Contains(err.Error(), "(línea 5, columna 1)") {
		t.Errorf("error sin ubicación esperada: %v", err)
	}
}

func TestResolveDestinationRejectsUnsafeNames(t *testing.T) {
	cases := []struct {
		name string
		url  *url.URL
		want string
	}{
		{
			name: "backslash",
			url:  &url.URL{Path: `/..\evil`},
			want: filepath.Join("/root/downloads", "svc", "download-1.bin"),
		},
		{
			name: "control character",
			url:  &url.URL{Path: "/\x00bad"},
			want: filepath.Join("/root/downloads", "svc", "download-1.bin"),
		},
		{
			name: "double dot",
			url:  &url.URL{Path: "/.."},
			want: filepath.Join("/root/downloads", "svc", "download-1.bin"),
		},
		{
			name: "valid name",
			url:  &url.URL{Path: "/file.txt"},
			want: filepath.Join("/root/downloads", "svc", "file.txt"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveDestination("/root/downloads", "svc", tc.url, 1)
			if err != nil {
				t.Fatalf("resolveDestination: %v", err)
			}
			if got != tc.want {
				t.Errorf("destino = %q, se esperaba %q", got, tc.want)
			}
		})
	}
}

func TestRenderConfigRejectsUnsupportedType(t *testing.T) {
	_, err := renderConfig([]serviceConfig{
		{
			service:    "svc",
			properties: []parser.Property{{Name: "port", Value: 1.5}},
		},
	})
	if err == nil {
		t.Fatal("se esperaba error por tipo no soportado")
	}
	if !strings.Contains(err.Error(), "tipo no soportado") {
		t.Errorf("error inesperado: %v", err)
	}
}

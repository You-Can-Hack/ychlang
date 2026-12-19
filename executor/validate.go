package executor

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/You-Can-Hack/ychlang/parser"
)

func buildPlan(recipe *parser.Recipe, registry *Registry, outputDir, configPath string) (*plan, error) {
	if recipe == nil {
		return nil, fmt.Errorf("receta nula")
	}
	if registry == nil {
		return nil, fmt.Errorf("registry nulo")
	}

	p := &plan{
		metadata: recipe.Metadata,
		services: make(map[string]Service),
	}

	// 1. Validate declarative services and instantiate one per declared name.
	for _, name := range recipe.Services {
		if name == "" {
			return nil, fmt.Errorf("servicio vacío en bloque declarative")
		}
		if _, duplicate := p.services[name]; duplicate {
			return nil, fmt.Errorf("servicio declarado duplicado %q", name)
		}

		service, ok := registry.New(name)
		if !ok {
			return nil, fmt.Errorf("servicio declarado %q no está registrado", name)
		}
		if service.Name() != name {
			return nil, fmt.Errorf(
				"servicio registrado como %q devolvió nombre %q",
				name,
				service.Name(),
			)
		}

		p.services[name] = service
		p.serviceOrder = append(p.serviceOrder, name)
	}

	downloadsRoot := filepath.Join(outputDir, "downloads")
	configured := make(map[string]bool)
	destinations := make(map[string]int)

	// 2. Walk instructions in file order, validating every one of them.
	for _, instruction := range recipe.Instructions {
		switch node := instruction.(type) {
		case parser.ConfigBlock:
			service, ok := p.services[node.Service]
			if !ok {
				return nil, fmt.Errorf(
					"servicio %q no declarado en declarative (línea %d, columna %d)",
					node.Service,
					node.Line,
					node.Column,
				)
			}
			if configured[node.Service] {
				return nil, fmt.Errorf(
					"bloque config duplicado para servicio %q (línea %d, columna %d)",
					node.Service,
					node.Line,
					node.Column,
				)
			}

			props := make(map[string]any, len(node.Properties))
			for _, prop := range node.Properties {
				if _, duplicate := props[prop.Name]; duplicate {
					return nil, fmt.Errorf(
						"propiedad duplicada %q en config de %q (línea %d, columna %d)",
						prop.Name,
						node.Service,
						prop.Line,
						prop.Column,
					)
				}
				if err := validateConfigValue(prop); err != nil {
					return nil, fmt.Errorf(
						"servicio %q, propiedad %q (línea %d, columna %d): %w",
						node.Service,
						prop.Name,
						prop.Line,
						prop.Column,
						err,
					)
				}
				props[prop.Name] = prop.Value
			}

			if err := service.Configure(props); err != nil {
				return nil, fmt.Errorf(
					"servicio %q (línea %d, columna %d): %w",
					node.Service,
					node.Line,
					node.Column,
					err,
				)
			}

			configured[node.Service] = true
			p.configs = append(p.configs, serviceConfig{
				service:    node.Service,
				properties: append([]parser.Property(nil), node.Properties...),
				line:       node.Line,
				column:     node.Column,
			})

		case parser.CallExpression:
			service, ok := p.services[node.Service]
			if !ok {
				return nil, fmt.Errorf(
					"servicio %q no declarado en declarative (línea %d, columna %d)",
					node.Service,
					node.Line,
					node.Column,
				)
			}
			if node.Method != "download" {
				return nil, fmt.Errorf(
					"método %q no soportado para servicio %q (línea %d, columna %d)",
					node.Method,
					node.Service,
					node.Line,
					node.Column,
				)
			}

			action, ok := service.Actions()[node.Method]
			if !ok || action == nil {
				return nil, fmt.Errorf(
					"acción %q no registrada para servicio %q (línea %d, columna %d)",
					node.Method,
					node.Service,
					node.Line,
					node.Column,
				)
			}

			if node.Argument == "" {
				return nil, fmt.Errorf(
					"URL vacía en %s.%s (línea %d, columna %d)",
					node.Service,
					node.Method,
					node.Line,
					node.Column,
				)
			}
			parsedURL, err := url.Parse(node.Argument)
			if err != nil ||
				(parsedURL.Scheme != "http" && parsedURL.Scheme != "https") ||
				parsedURL.Host == "" {
				return nil, fmt.Errorf(
					"URL inválida %q en %s.%s (línea %d, columna %d): debe ser http o https con host",
					node.Argument,
					node.Service,
					node.Method,
					node.Line,
					node.Column,
				)
			}

			index := len(p.downloads) + 1
			destination, err := resolveDestination(downloadsRoot, node.Service, parsedURL, index)
			if err != nil {
				return nil, fmt.Errorf(
					"%s.%s (línea %d, columna %d): %w",
					node.Service,
					node.Method,
					node.Line,
					node.Column,
					err,
				)
			}
			if previousLine, duplicate := destinations[destination]; duplicate {
				return nil, fmt.Errorf(
					"destino de descarga duplicado %q (línea %d y línea %d)",
					destination,
					previousLine,
					node.Line,
				)
			}
			if samePath(destination, configPath) {
				return nil, fmt.Errorf(
					"el archivo de configuración %q colisiona con el destino de descarga (línea %d, columna %d)",
					configPath,
					node.Line,
					node.Column,
				)
			}
			destinations[destination] = node.Line

			p.downloads = append(p.downloads, downloadTask{
				request: Request{
					Service:     node.Service,
					Method:      node.Method,
					Argument:    node.Argument,
					Destination: destination,
					Line:        node.Line,
					Column:      node.Column,
				},
				action: action,
			})

		default:
			return nil, fmt.Errorf("instrucción desconocida %T", instruction)
		}
	}

	// 3. Let every service verify it is ready to run.
	for _, name := range p.serviceOrder {
		if err := p.services[name].Validate(); err != nil {
			return nil, fmt.Errorf("servicio %q: configuración inválida: %w", name, err)
		}
	}

	return p, nil
}

func validateConfigValue(prop parser.Property) error {
	switch value := prop.Value.(type) {
	case string:
		if strings.ContainsAny(value, "\n\r\x00") {
			return fmt.Errorf("el valor no puede contener saltos de línea ni caracteres nulos")
		}
	case int:
		_ = value
	default:
		return fmt.Errorf("tipo de valor no soportado %T", prop.Value)
	}
	return nil
}

func resolveDestination(downloadsRoot, service string, parsedURL *url.URL, index int) (string, error) {
	serviceDir := filepath.Join(downloadsRoot, service)

	filename := ""
	if parsedURL != nil {
		filename = path.Base(parsedURL.Path)
		if decoded, err := url.PathUnescape(filename); err == nil {
			filename = decoded
		}
	}

	if !isSafeFilename(filename) {
		filename = fmt.Sprintf("download-%d.bin", index)
	}

	destination := filepath.Clean(filepath.Join(serviceDir, filename))
	rel, err := filepath.Rel(filepath.Clean(serviceDir), destination)
	if err != nil ||
		rel == "." ||
		rel == ".." ||
		strings.HasPrefix(rel, ".."+string(os.PathSeparator)) ||
		filepath.IsAbs(rel) {
		return "", fmt.Errorf("destino de descarga fuera del directorio permitido")
	}

	return destination, nil
}

func isSafeFilename(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	if len(name) > 200 {
		return false
	}
	if strings.ContainsAny(name, `/\`) {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func samePath(a, b string) bool {
	return filepath.Clean(a) == filepath.Clean(b)
}

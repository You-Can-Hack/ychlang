package services

import (
	"fmt"
	"sort"
)

type serviceConfig struct {
	port   int
	script string
}

func (c *serviceConfig) configure(service string, props map[string]any) error {
	names := make([]string, 0, len(props))
	for name := range props {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		value := props[name]

		switch name {
		case "port":
			port, ok := value.(int)
			if !ok {
				return fmt.Errorf("%s: la propiedad %q debe ser un número", service, name)
			}
			if port < 1 || port > 65535 {
				return fmt.Errorf("%s: puerto fuera de rango: %d", service, port)
			}
			c.port = port

		case "script":
			script, ok := value.(string)
			if !ok {
				return fmt.Errorf("%s: la propiedad %q debe ser un string", service, name)
			}
			if script == "" {
				return fmt.Errorf("%s: la propiedad %q no puede estar vacía", service, name)
			}
			c.script = script

		default:
			return fmt.Errorf("%s: propiedad desconocida %q", service, name)
		}
	}

	return nil
}

func (c *serviceConfig) validate(service string) error {
	if c.port < 1 || c.port > 65535 {
		return fmt.Errorf("%s: puerto inválido %d", service, c.port)
	}
	return nil
}

package services

import (
	"fmt"

	"github.com/You-Can-Hack/ychlang/executor"
)

func RegisterAll(registry *executor.Registry) error {
	if registry == nil {
		return fmt.Errorf("registry nulo")
	}

	if err := registry.Register("ssh", func() executor.Service {
		return NewSSH()
	}); err != nil {
		return fmt.Errorf("registrar ssh: %w", err)
	}

	if err := registry.Register("vsfpd", func() executor.Service {
		return NewVSFPD()
	}); err != nil {
		return fmt.Errorf("registrar vsfpd: %w", err)
	}

	return nil
}

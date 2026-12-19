package executor

import (
	"context"
	"fmt"
)

// Request describes a single action invocation resolved from the recipe.
type Request struct {
	Service     string
	Method      string
	Argument    string
	Destination string
	Line        int
	Column      int
}

// Action executes a resolved action. Implementations must be safe for
// concurrent use once the service has been configured and validated.
type Action func(ctx context.Context, req Request) error

// Service is the contract implemented by every declarative service.
//
// Configure and Validate must only mutate/read in-memory state: they must not
// perform network or filesystem operations.
type Service interface {
	Name() string
	Configure(props map[string]any) error
	Validate() error
	Actions() map[string]Action
}

// Factory creates a fresh service instance for one execution.
type Factory func() Service

// Registry maps declarative service names to their factories.
type Registry struct {
	factories map[string]Factory
}

func NewRegistry() *Registry {
	return &Registry{
		factories: make(map[string]Factory),
	}
}

func (r *Registry) Register(name string, factory Factory) error {
	if name == "" {
		return fmt.Errorf("no se puede registrar un servicio con nombre vacío")
	}
	if factory == nil {
		return fmt.Errorf("no se puede registrar %q con factory nula", name)
	}
	if _, exists := r.factories[name]; exists {
		return fmt.Errorf("servicio %q ya registrado", name)
	}

	r.factories[name] = factory
	return nil
}

func (r *Registry) New(name string) (Service, bool) {
	factory, ok := r.factories[name]
	if !ok {
		return nil, false
	}

	service := factory()
	if service == nil {
		return nil, false
	}

	return service, true
}

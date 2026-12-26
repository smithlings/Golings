package registry

import (
	"errors"
	"fmt"
)

// The reasons Find can give.
var (
	ErrNotFound   = errors.New("not found")
	ErrDisabled   = errors.New("disabled")
	ErrBlocked    = errors.New("blocked")
	ErrDeprecated = errors.New("deprecated")
)

// Service is one entry of the registry.
type Service struct {
	Name       string
	Addr       string
	Enabled    bool
	Deprecated bool
	Blocked    bool
}

// Registry holds the services by name.
type Registry struct {
	byName map[string]Service
}

// NewRegistry returns a registry of the given services.
func NewRegistry(services ...Service) *Registry {
	r := &Registry{byName: make(map[string]Service)}
	for _, s := range services {
		r.byName[s.Name] = s
	}
	return r
}

// Find returns the named service, or an error that says why it cannot.
func (r *Registry) Find(name string) (Service, error) {
	s, ok := r.byName[name]
	if !ok {
		return Service{}, fmt.Errorf("service %q: %w", name, ErrNotFound)
	}
	if !s.Enabled {
		return Service{}, fmt.Errorf("service %q: %w", name, ErrDisabled)
	}
	if s.Blocked {
		return Service{}, fmt.Errorf("service %q: %w", name, ErrBlocked)
	}
	if s.Deprecated {
		return Service{}, fmt.Errorf("service %q: %w", name, ErrDeprecated)
	}
	return s, nil
}

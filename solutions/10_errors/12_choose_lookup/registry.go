// A service registry answers one question for the gateway: where does this
// service live? When it cannot answer, the gateway needs to know why, so it
// can answer 404 for an unknown name and 503 for a switched-off one. Find
// does not tell a switched-off service from a working one yet.
//
// Done when:
//
//   - Find, on a registry made by NewRegistry from Service values, returns the
//     service when it exists and is enabled.
//   - For an unknown name, errors.Is(err, ErrNotFound) is true.
//   - For a service that is switched off, errors.Is(err, ErrDisabled) is true.
//   - The error message names the service, and the Service next to an error is
//     the zero Service.
package registry

import (
	"errors"
	"fmt"
)

// The reasons Find can give.
var (
	ErrNotFound = errors.New("not found")
	ErrDisabled = errors.New("disabled")
)

// Service is one entry of the registry.
type Service struct {
	Name    string
	Addr    string
	Enabled bool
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
	return s, nil
}

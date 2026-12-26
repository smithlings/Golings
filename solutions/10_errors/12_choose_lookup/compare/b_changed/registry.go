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

// Kind says why a lookup failed.
type Kind int

const (
	NotFound Kind = iota
	Disabled
	Blocked
	Outdated
)

// LookupError is a failed lookup of one service.
type LookupError struct {
	Name string
	Kind Kind
}

func (e *LookupError) Error() string {
	switch e.Kind {
	case NotFound:
		return fmt.Sprintf("service %q: %s", e.Name, ErrNotFound)
	case Disabled:
		return fmt.Sprintf("service %q: %s", e.Name, ErrDisabled)
	case Blocked:
		return fmt.Sprintf("service %q: %s", e.Name, ErrBlocked)
	case Outdated:
		return fmt.Sprintf("service %q: %s", e.Name, ErrDeprecated)
	}
	return fmt.Sprintf("service %q: lookup failed", e.Name)
}

// Is makes errors.Is(err, ErrNotFound) and the like work.
func (e *LookupError) Is(target error) bool {
	switch e.Kind {
	case NotFound:
		return target == ErrNotFound
	case Disabled:
		return target == ErrDisabled
	case Blocked:
		return target == ErrBlocked
	case Outdated:
		return target == ErrDeprecated
	}
	return false
}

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
		return Service{}, &LookupError{Name: name, Kind: NotFound}
	}
	if !s.Enabled {
		return Service{}, &LookupError{Name: name, Kind: Disabled}
	}
	if s.Blocked {
		return Service{}, &LookupError{Name: name, Kind: Blocked}
	}
	if s.Deprecated {
		return Service{}, &LookupError{Name: name, Kind: Outdated}
	}
	return s, nil
}

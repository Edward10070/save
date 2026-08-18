package module

import (
	"errors"
	"fmt"
	"sort"
)

var (
	ErrInvalidDescriptor = errors.New("invalid module descriptor")
	ErrDuplicateModule   = errors.New("duplicate module")
)

// Descriptor describes one independently deployable backend module. It is
// deliberately free of transport-specific implementation details so the
// same catalog can be used by HTTP, gRPC and background-worker entrypoints.
type Descriptor struct {
	Name         string
	Version      string
	Dependencies []string
	Capabilities []string
}

// Registry is the application-level module catalog. The registry owns its
// descriptors and returns copies, which prevents one service from mutating
// another service's module metadata at runtime.
type Registry struct {
	descriptors map[string]Descriptor
}

func NewRegistry(descriptors ...Descriptor) (*Registry, error) {
	registry := &Registry{descriptors: make(map[string]Descriptor, len(descriptors))}
	for _, descriptor := range descriptors {
		if descriptor.Name == "" || descriptor.Version == "" {
			return nil, fmt.Errorf("%w: name and version are required", ErrInvalidDescriptor)
		}
		if _, exists := registry.descriptors[descriptor.Name]; exists {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateModule, descriptor.Name)
		}
		registry.descriptors[descriptor.Name] = cloneDescriptor(descriptor)
	}
	return registry, nil
}

func (r *Registry) Lookup(name string) (Descriptor, bool) {
	if r == nil {
		return Descriptor{}, false
	}
	descriptor, ok := r.descriptors[name]
	if !ok {
		return Descriptor{}, false
	}
	return cloneDescriptor(descriptor), true
}

func (r *Registry) List() []Descriptor {
	if r == nil {
		return nil
	}
	names := make([]string, 0, len(r.descriptors))
	for name := range r.descriptors {
		names = append(names, name)
	}
	sort.Strings(names)
	result := make([]Descriptor, 0, len(names))
	for _, name := range names {
		result = append(result, cloneDescriptor(r.descriptors[name]))
	}
	return result
}

// BuiltinRegistry is the canonical catalog for the current backend. Each
// entry maps to a standalone cmd/* executable; infrastructure such as Mongo,
// Redis and Kafka stays outside the application module graph.
func BuiltinRegistry() *Registry {
	registry, err := NewRegistry(
		Descriptor{
			Name:         "api-gateway",
			Version:      "v1",
			Dependencies: []string{"incident-service"},
			Capabilities: []string{"http", "swagger"},
		},
		Descriptor{
			Name:         "user-service",
			Version:      "v1",
			Capabilities: []string{"http", "grpc", "auth", "friends"},
		},
		Descriptor{
			Name:         "incident-service",
			Version:      "v1",
			Capabilities: []string{"http", "grpc", "incident"},
		},
		Descriptor{
			Name:         "im-service",
			Version:      "v1",
			Dependencies: []string{"user-service"},
			Capabilities: []string{"grpc", "message-store", "kafka-consumer"},
		},
		Descriptor{
			Name:         "im-gateway",
			Version:      "v1",
			Dependencies: []string{"im-service"},
			Capabilities: []string{"http", "websocket"},
		},
		Descriptor{
			Name:         "market-service",
			Version:      "v1",
			Capabilities: []string{"http", "market"},
		},
		Descriptor{
			Name:         "risk-service",
			Version:      "v1",
			Capabilities: []string{"http", "risk", "event-consumer"},
		},
		Descriptor{
			Name:         "voice-orchestrator",
			Version:      "v1",
			Capabilities: []string{"http", "voice", "event-producer"},
		},
	)
	if err != nil {
		panic(err)
	}
	return registry
}

func cloneDescriptor(descriptor Descriptor) Descriptor {
	descriptor.Dependencies = append([]string(nil), descriptor.Dependencies...)
	descriptor.Capabilities = append([]string(nil), descriptor.Capabilities...)
	return descriptor
}

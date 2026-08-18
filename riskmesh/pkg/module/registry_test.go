package module

import (
	"errors"
	"reflect"
	"testing"
)

func TestRegistryRejectsInvalidAndDuplicateDescriptors(t *testing.T) {
	if _, err := NewRegistry(Descriptor{Name: "missing-version"}); !errors.Is(err, ErrInvalidDescriptor) {
		t.Fatalf("invalid descriptor error=%v", err)
	}
	if _, err := NewRegistry(
		Descriptor{Name: "user-service", Version: "v1"},
		Descriptor{Name: "user-service", Version: "v2"},
	); !errors.Is(err, ErrDuplicateModule) {
		t.Fatalf("duplicate descriptor error=%v", err)
	}
}

func TestRegistryReturnsSortedDefensiveCopies(t *testing.T) {
	registry, err := NewRegistry(
		Descriptor{Name: "b", Version: "v1", Dependencies: []string{"a"}, Capabilities: []string{"http"}},
		Descriptor{Name: "a", Version: "v1"},
	)
	if err != nil {
		t.Fatal(err)
	}
	list := registry.List()
	if got := []string{list[0].Name, list[1].Name}; !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("names=%v", got)
	}
	list[1].Dependencies[0] = "changed"
	descriptor, ok := registry.Lookup("b")
	if !ok || descriptor.Dependencies[0] != "a" {
		t.Fatalf("registry leaked mutable descriptor: %+v", descriptor)
	}
}

func TestBuiltinRegistryContainsStandaloneServices(t *testing.T) {
	registry := BuiltinRegistry()
	for _, name := range []string{"user-service", "im-service", "im-gateway", "market-service", "risk-service"} {
		if _, ok := registry.Lookup(name); !ok {
			t.Fatalf("missing builtin module %q", name)
		}
	}
}

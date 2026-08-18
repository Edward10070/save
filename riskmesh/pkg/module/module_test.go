package module

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestRuntimeLifecycleAndReverseStop(t *testing.T) {
	var calls []string
	first := FuncModule{ModuleName: "first", OnStart: func(context.Context) error { calls = append(calls, "start:first"); return nil }, OnStop: func(context.Context) error { calls = append(calls, "stop:first"); return nil }, OnHealth: func(context.Context) error { calls = append(calls, "health:first"); return nil }}
	second := FuncModule{ModuleName: "second", OnStart: func(context.Context) error { calls = append(calls, "start:second"); return nil }, OnStop: func(context.Context) error { calls = append(calls, "stop:second"); return nil }, OnHealth: func(context.Context) error { calls = append(calls, "health:second"); return nil }}
	runtime := NewRuntime(first, second)
	if err := runtime.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Health(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Stop(t.Context()); err != nil {
		t.Fatal(err)
	}
	want := []string{"start:first", "start:second", "health:first", "health:second", "stop:second", "stop:first"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls=%v want=%v", calls, want)
	}
}

func TestRuntimeRollsBackWhenStartFails(t *testing.T) {
	var stopped bool
	wantErr := errors.New("start failed")
	runtime := NewRuntime(
		FuncModule{ModuleName: "first", OnStop: func(context.Context) error { stopped = true; return nil }},
		FuncModule{ModuleName: "second", OnStart: func(context.Context) error { return wantErr }},
	)
	if err := runtime.Start(t.Context()); !errors.Is(err, wantErr) || !stopped {
		t.Fatalf("start error=%v stopped=%v", err, stopped)
	}
}

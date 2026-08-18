// Package module defines the lifecycle contract used by independently
// deployable RiskMesh modules.
package module

import (
	"context"
	"errors"
)

type Module interface {
	Name() string
	Start(context.Context) error
	Stop(context.Context) error
	Health(context.Context) error
}

type Runtime struct {
	modules []Module
}

func NewRuntime(modules ...Module) *Runtime {
	return &Runtime{modules: append([]Module(nil), modules...)}
}

func (r *Runtime) Start(ctx context.Context) error {
	started := make([]Module, 0, len(r.modules))
	for _, current := range r.modules {
		if err := current.Start(ctx); err != nil {
			_ = r.stopStarted(context.Background(), started)
			return err
		}
		started = append(started, current)
	}
	return nil
}

func (r *Runtime) Stop(ctx context.Context) error {
	return r.stopStarted(ctx, r.modules)
}

func (r *Runtime) Health(ctx context.Context) error {
	for _, current := range r.modules {
		if err := current.Health(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runtime) stopStarted(ctx context.Context, modules []Module) error {
	var first error
	for index := len(modules) - 1; index >= 0; index-- {
		if err := modules[index].Stop(ctx); err != nil && first == nil {
			first = err
		}
	}
	return first
}

type FuncModule struct {
	ModuleName string
	OnStart    func(context.Context) error
	OnStop     func(context.Context) error
	OnHealth   func(context.Context) error
}

func (m FuncModule) Name() string { return m.ModuleName }

func (m FuncModule) Start(ctx context.Context) error {
	if m.OnStart == nil {
		return nil
	}
	return m.OnStart(ctx)
}

func (m FuncModule) Stop(ctx context.Context) error {
	if m.OnStop == nil {
		return nil
	}
	return m.OnStop(ctx)
}

func (m FuncModule) Health(ctx context.Context) error {
	if m.OnHealth == nil {
		return nil
	}
	return m.OnHealth(ctx)
}

var ErrNotImplemented = errors.New("module operation is not implemented")

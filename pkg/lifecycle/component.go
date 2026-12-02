package lifecycle

import (
	"context"
)

type (
	phaseFn      func(ctx context.Context) error
	afterPhaseFn func(ctx context.Context, report Report)
)

type component struct {
	name       string
	startupFn  phaseFn
	shutdownFn phaseFn

	afterStartupFn  afterPhaseFn
	afterShutdownFn afterPhaseFn
}

func newComponent(name string, c Component) *component {
	comp := &component{
		name:       name,
		startupFn:  c.Startup,
		shutdownFn: c.Shutdown,
	}

	if afterStarter, ok := c.(AfterStarter); ok {
		comp.afterStartupFn = afterStarter.AfterStartup
	}

	if afterShutdowner, ok := c.(AfterShutdowner); ok {
		comp.afterShutdownFn = afterShutdowner.AfterShutdown
	}

	return comp
}

func (c *component) startup(ctx context.Context) error {
	return c.startupFn(ctx)
}

func (c *component) shutdown(ctx context.Context) error {
	return c.shutdownFn(ctx)
}

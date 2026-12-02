package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/RomanDeveloperGit/go-lifecycle/pkg/lifecycle"
)

// cache имитирует компонент, который может упасть при запуске.
type cache struct {
	addr        string
	failStartup bool
}

func (c *cache) Startup(ctx context.Context) error {
	log.Printf("cache: connecting to %s", c.addr)

	if c.failStartup {
		return errors.New("connection refused")
	}

	if err := sleep(ctx, 50*time.Millisecond); err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	return nil
}

func (c *cache) AfterStartup(_ context.Context, report lifecycle.Report) {
	if report.Err != nil {
		log.Printf("cache: startup failed: %v", report.Err)
		return
	}

	log.Print("cache: ready")
}

func (c *cache) Shutdown(context.Context) error {
	return nil
}

func (c *cache) AfterShutdown(_ context.Context, report lifecycle.Report) {
	if report.Err != nil {
		log.Printf("cache: shutdown failed: %v", report.Err)
		return
	}

	log.Print("cache: connection closed")
}

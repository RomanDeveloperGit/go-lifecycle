package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/RomanDeveloperGit/go-lifecycle/pkg/lifecycle"
)

// postgres имитирует компонент с небыстрым подключением к базе данных.
type postgres struct {
	dsn string
}

func (p *postgres) Startup(ctx context.Context) error {
	log.Printf("postgres: connecting to %s", p.dsn)

	if err := sleep(ctx, 300*time.Millisecond); err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	return nil
}

func (p *postgres) AfterStartup(_ context.Context, report lifecycle.Report) {
	if report.Err != nil {
		log.Printf("postgres: startup failed: %v", report.Err)
		return
	}

	log.Print("postgres: ready")
}

func (p *postgres) Shutdown(ctx context.Context) error {
	if err := sleep(ctx, 100*time.Millisecond); err != nil {
		return fmt.Errorf("close pool: %w", err)
	}

	return nil
}

func (p *postgres) AfterShutdown(_ context.Context, report lifecycle.Report) {
	if report.Err != nil {
		log.Printf("postgres: shutdown failed: %v", report.Err)
		return
	}

	log.Print("postgres: connection pool closed")
}

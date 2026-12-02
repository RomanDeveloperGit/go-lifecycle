package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/RomanDeveloperGit/go-lifecycle/pkg/lifecycle"
)

// httpServer оборачивает стандартный http.Server в компонент lifecycle.
type httpServer struct {
	addr       string
	listenAddr string
	srv        *http.Server
}

func (s *httpServer) Startup(context.Context) error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.addr, err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
	})

	s.srv = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	s.listenAddr = listener.Addr().String()

	go func() {
		if err := s.srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("http: serve: %v", err)
		}
	}()

	return nil
}

func (s *httpServer) AfterStartup(_ context.Context, report lifecycle.Report) {
	if report.Err != nil {
		log.Printf("http: startup failed: %v", report.Err)
		return
	}

	log.Printf("http: listening on http://%s/health", s.listenAddr)
}

func (s *httpServer) Shutdown(ctx context.Context) error {
	if s.srv == nil {
		return nil
	}

	return s.srv.Shutdown(ctx)
}

func (s *httpServer) AfterShutdown(_ context.Context, report lifecycle.Report) {
	if report.Err != nil {
		log.Printf("http: shutdown failed: %v", report.Err)
		return
	}

	if s.srv != nil {
		log.Print("http: stopped")
	}
}

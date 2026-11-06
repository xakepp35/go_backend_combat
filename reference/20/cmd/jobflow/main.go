package main

import (
	"context"
	"errors"
	"fmt"
	"jobflow/internal/api"
	"jobflow/internal/app"
	"jobflow/internal/jobs"
	"jobflow/internal/postgres"
	"jobflow/pkg"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	store, err := postgres.Open(startup, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer store.Close()
	if err := store.Migrate(startup); err != nil {
		return err
	}
	mux := api.New(app.New(store))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		probe, done := context.WithTimeout(r.Context(), time.Second)
		defer done()
		if err := store.Ping(probe); err != nil {
			api.WriteJSON(w, 503, pkg.HealthResponse{Status: "unavailable"})
			return
		}
		api.WriteJSON(w, 200, pkg.HealthResponse{Status: "ok"})
	})
	var workerErr error
	workerFinished := false
	workerDone := make(chan error, 1)
	if _, err := store.RecoverJobs(startup, pkg.RecoverJobsRequest{}); err != nil {
		return err
	}
	cancel()
	api.RegisterJobs(mux, app.NewJobService(store))
	runner := jobs.NewRunner(store, jobs.WordCounter{})
	go func() {
		_, err := runner.Run(ctx, pkg.RunJobsRequest{Workers: pkg.DefaultJobWorkers})
		workerDone <- err
	}()

	server := &http.Server{Addr: httpAddress(), Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	failures := make(chan error, 1)
	go func() { failures <- server.ListenAndServe() }()
	slog.Info("server started", "address", server.Addr)
	var serveErr error
	serveFinished := false
	select {
	case <-ctx.Done():
	case serveErr = <-failures:
		serveFinished = true
	case workerErr = <-workerDone:
		workerFinished = true
	}
	cleanup, done := context.WithTimeout(context.Background(), 5*time.Second)
	defer done()
	shutdownErr := server.Shutdown(cleanup)
	if shutdownErr != nil {
		_ = server.Close()
	}
	if !serveFinished {
		serveErr = <-failures
	}
	stop()
	if !workerFinished {
		workerErr = <-workerDone
	}
	if errors.Is(workerErr, context.Canceled) {
		workerErr = nil
	}
	if errors.Is(serveErr, http.ErrServerClosed) {
		serveErr = nil
	}
	return errors.Join(serveErr, workerErr, shutdownErr)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func httpAddress() string {
	if addr := os.Getenv("HTTP_ADDR"); addr != "" {
		return addr
	}
	return "127.0.0.1:8080"
}

// Command odyssey runs the Odyssey HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	// Bundles the time zone database into the binary, so zones load in a minimal container too.
	_ "time/tzdata"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/config"
	"github.com/chetansinghsajwan/odyssey/backend/internal/database"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/server"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// shutdownTimeout is how long in-flight requests get to finish after a stop signal. Cloud Run
// gives a container 10 seconds after SIGTERM, so this stays below that.
const shutdownTimeout = 8 * time.Second

// main loads the settings and runs the server, exiting with an error message when it fails.
func main() {
	err := run()
	if err != nil {
		slog.Error("odyssey stopped", "error", err)
		os.Exit(1)
	}
}

// run serves the API until a stop signal arrives, then lets in-flight requests finish.
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	receiptStore, err := receipts.NewDiskStore(cfg.ReceiptsDir)
	if err != nil {
		return err
	}

	httpServer := &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Port),
		Handler: server.New(server.Dependencies{
			Database:   pool,
			Accounts:   accounts.New(pool),
			Workspaces: workspaces.NewStore(pool),
			Tasks:      tasks.New(pool),
			Finance:    finance.New(pool, receiptStore),
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("odyssey listening", "addr", httpServer.Addr)
		serveErr <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	slog.Info("odyssey shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	err = httpServer.Shutdown(shutdownCtx)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shut down: %w", err)
	}

	return nil
}

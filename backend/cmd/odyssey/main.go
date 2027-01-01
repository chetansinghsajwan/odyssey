// Command odyssey runs the Odyssey HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	// Bundles the time zone database into the binary, so zones load in a minimal container too.
	_ "time/tzdata"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/avatars"
	"github.com/chetansinghsajwan/odyssey/backend/internal/config"
	"github.com/chetansinghsajwan/odyssey/backend/internal/database"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/habits"
	"github.com/chetansinghsajwan/odyssey/backend/internal/logging"
	"github.com/chetansinghsajwan/odyssey/backend/internal/mood"
	"github.com/chetansinghsajwan/odyssey/backend/internal/notes"
	"github.com/chetansinghsajwan/odyssey/backend/internal/oauth"
	"github.com/chetansinghsajwan/odyssey/backend/internal/projects"
	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/server"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/timeentries"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// shutdownTimeout is how long in-flight requests get to finish after a stop signal. Cloud Run
// gives a container 10 seconds after SIGTERM, so this stays below that.
const shutdownTimeout = 8 * time.Second

// The connection timeouts of the HTTP server. The read and write timeouts cover a whole request
// and response, so they are generous enough for a receipt of 10 MB on a slow phone connection.
// Ordinary requests get a shorter deadline inside the handler.
const (
	readTimeout       = 2 * time.Minute
	writeTimeout      = 2 * time.Minute
	idleTimeout       = 2 * time.Minute
	readHeaderTimeout = 5 * time.Second
)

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

	// Every slog call in the server, and the standard log package, now writes through this logger.
	slog.SetDefault(logging.New(os.Stdout, cfg.LogLevel, cfg.LogFormat))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL, cfg.PoolMaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()

	receiptStore, err := newReceiptStore(cfg)
	if err != nil {
		return err
	}

	accountService := accounts.New(pool)
	financeService := finance.New(pool, receiptStore)
	avatarService := avatars.New(pool, receiptStore)

	go accountService.RunSessionPurge(ctx)
	go sweepReceipts(ctx, receiptStore, financeService, avatarService)

	httpServer := &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Port),
		Handler: server.New(server.Dependencies{
			Database:     pool,
			Accounts:     accountService,
			Workspaces:   workspaces.NewStore(pool),
			Tasks:        tasks.New(pool),
			Finance:      financeService,
			Projects:     projects.New(pool),
			Notes:        notes.New(pool),
			TimeEntries:  timeentries.New(pool),
			Habits:       habits.New(pool),
			Mood:         mood.New(pool),
			Avatars:      avatarService,
			Social:       newSocialSignIn(cfg),
			CORSOrigins:  cfg.CORSOrigins,
			TrustedProxy: cfg.TrustedProxy,
		}),
		// Errors of the HTTP server itself, such as a panic in a handler, go to the same log.
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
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

// sweepReceipts deletes the files in the receipt store that neither a live receipt nor a profile
// picture points at, and logs how many. It runs once at startup, in the background, so a large
// directory does not delay the server.
func sweepReceipts(ctx context.Context, store receipts.Store, finances *finance.Service, pictures *avatars.Service) {
	liveKeys := func(ctx context.Context) (map[uuid.UUID]bool, error) {
		live, err := finances.LiveReceiptKeys(ctx)
		if err != nil {
			return nil, err
		}

		keys, err := pictures.LiveKeys(ctx)
		if err != nil {
			return nil, err
		}

		maps.Copy(live, keys)

		return live, nil
	}

	count, err := receipts.Sweep(ctx, store, liveKeys, receipts.OrphanAge)
	if err != nil {
		slog.Error("sweep the receipt files", "error", err)

		return
	}

	slog.Info("swept the receipt files", "deleted", count)
}

// newReceiptStore returns the bucket store when object storage is set, and the disk store otherwise.
func newReceiptStore(cfg config.Config) (receipts.Store, error) {
	if cfg.ObjectStorage == nil {
		return receipts.NewDiskStore(cfg.ReceiptsDir)
	}

	return receipts.NewS3Store(receipts.S3Settings{
		Endpoint:        cfg.ObjectStorage.Endpoint,
		Region:          cfg.ObjectStorage.Region,
		Bucket:          cfg.ObjectStorage.Bucket,
		AccessKeyID:     cfg.ObjectStorage.AccessKeyID,
		SecretAccessKey: cfg.ObjectStorage.SecretAccessKey,
	})
}

// newSocialSignIn sets up the providers that the configuration enables.
func newSocialSignIn(cfg config.Config) server.SocialSignIn {
	social := server.SocialSignIn{
		Client:        oauth.NewClient(nil),
		Providers:     map[string]oauth.Provider{},
		PublicBaseURL: cfg.PublicBaseURL,
		RedirectURIs:  cfg.AuthRedirectURIs,
	}

	if cfg.Google != nil {
		social.Providers["google"] = oauth.Google(cfg.Google.ClientID, cfg.Google.ClientSecret)
	}

	return social
}

// Command keyforge-chains serves KeyForge Chains: a daily puzzle of 16
// KeyForge cards to sort into 4 groups, past days back to 2018, and random
// puzzles, at chains.keyforge.cards.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
	"github.com/dmikalova/keyforge-chains/internal/config"
	"github.com/dmikalova/keyforge-chains/internal/feedback"
	"github.com/dmikalova/keyforge-chains/internal/server"
	"github.com/dmikalova/keyforge-chains/internal/store"
)

const (
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 20 * time.Second
	startupTimeout    = 30 * time.Second
	datasetTimeout    = 90 * time.Second
)

func main() {
	if err := run(); err != nil {
		slog.Error("keyforge-chains stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	secretsPath := flag.String(
		"secrets",
		config.DefaultSecretsPath,
		"path to the mounted config secret",
	)
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(log)

	cfg, err := config.Load(*secretsPath)
	if err != nil {
		return fmt.Errorf("load the configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startCtx, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()

	db, err := store.Open(startCtx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	// The first load of the card data runs before the server starts, so the
	// first request can make a puzzle. If it fails, the loader tries again
	// at each interval.
	loader := catalog.NewLoader(cfg.DatasetURL, log)

	loadCtx, cancelLoad := context.WithTimeout(ctx, datasetTimeout)
	if err := loader.Refresh(loadCtx); err != nil {
		log.Warn("first load of the card data", "error", err)
	}

	cancelLoad()

	go loader.Run(ctx)

	if cfg.PregenAccount == "" {
		log.Warn("no PREGEN_SERVICE_ACCOUNT: the pregen route is off")
	}

	var fb http.Handler
	if cfg.DiscordWebhook != "" {
		fb = feedback.New(cfg.DiscordWebhook, log)
	} else {
		log.Warn("no DISCORD_WEBHOOK: the feedback form is off")
	}

	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: server.New(server.Options{
			Store:         db,
			Catalog:       loader,
			Feedback:      fb,
			PregenAccount: cfg.PregenAccount,
			Logger:        log,
		}).Handler(),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	errs := make(chan error, 1)

	go func() {
		log.Info("listening", "port", cfg.Port)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errs <- err
		}
	}()

	select {
	case err := <-errs:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
		log.Info("shutting down")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down: %w", err)
	}

	return nil
}

// Command api is the entry point for the HTTP service.
//
// main() is deliberately thin: it delegates to run(), which performs the
// explicit bootstrap ladder in order and returns an error instead of calling
// os.Exit, so shutdown always runs. The ladder is:
//
//	Config → Logger → Metrics → Database → Redis → Repositories → Services →
//	HTTP → Workers → Graceful shutdown
//
// Every dependency is constructed explicitly and passed down. There is no DI
// framework, no service locator, and no global state.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rundock-dev/go-template/internal/config"
	"github.com/rundock-dev/go-template/internal/database"
	httpsrv "github.com/rundock-dev/go-template/internal/http"
	"github.com/rundock-dev/go-template/internal/logger"
	"github.com/rundock-dev/go-template/internal/metrics"
	"github.com/rundock-dev/go-template/internal/redis"
	"github.com/rundock-dev/go-template/internal/repository"
	"github.com/rundock-dev/go-template/internal/service"
	"github.com/rundock-dev/go-template/internal/worker"
)

// Build information, injected at release time via -ldflags. See .goreleaser.yaml.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	if err := run(); err != nil {
		// The logger may not exist yet if config/logging failed, so use stderr.
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	// Root context is cancelled on SIGINT/SIGTERM; this drives graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// 1. Config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// 2. Logger
	log := logger.New(cfg.Log)
	log.Info("starting application",
		"env", cfg.Env, "version", version, "commit", commit, "build_date", date)

	// 3. Metrics
	var mx *metrics.Metrics
	if cfg.Metrics.Enabled {
		mx = metrics.New()
		log.Info("metrics enabled", "path", cfg.Metrics.Path)
	}

	// 4. Database
	db, err := database.New(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer db.Close()
	log.Info("database connected")

	// 5. Redis
	rdb, err := redis.New(ctx, cfg.Redis)
	if err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}
	defer func() { _ = rdb.Close() }()
	log.Info("redis connected")

	// 6. Repositories
	userRepo := repository.NewUserRepository(db)

	// 7. Services
	userSvc := service.NewUserService(userRepo)

	// 8. HTTP
	router := httpsrv.NewRouter(httpsrv.RouterDeps{
		Config:      cfg.HTTP,
		Log:         log,
		Metrics:     mx,
		MetricsPath: cfg.Metrics.Path,
		UserService: userSvc,
		Checks: []httpsrv.HealthCheck{
			{Name: "database", Check: func(ctx context.Context) error { return db.Ping(ctx) }},
			{Name: "redis", Check: func(ctx context.Context) error { return rdb.Ping(ctx).Err() }},
		},
	})
	server := httpsrv.NewServer(cfg.HTTP, log, router)

	// 9. Workers
	workers := worker.NewManager(log, worker.NewHeartbeat(log, 30*time.Second))

	serverErr := make(chan error, 1)
	go func() { serverErr <- server.Start() }()

	workersDone := make(chan struct{})
	go func() {
		workers.Start(ctx)
		close(workersDone)
	}()

	// Block until a shutdown signal arrives or the server fails fatally.
	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-serverErr:
		if err != nil {
			return fmt.Errorf("http server failed: %w", err)
		}
	}

	// 10. Graceful shutdown.
	stop() // stop trapping signals and cancel ctx so workers wind down
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful http shutdown failed", "error", err)
	}
	<-workersDone
	log.Info("shutdown complete")
	return nil
}

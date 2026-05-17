package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"visa/internal/accounts"
	"visa/internal/config"
	"visa/internal/db"
	"visa/internal/handlers"
	applog "visa/pkg/logging"
	"visa/internal/routes"
	"visa/internal/transactions"
	"visa/pkg/observability"

	"go.uber.org/zap"
)

// @title           Transactions Service API
// @version         1.0
// @description     HTTP API for cardholder accounts and transactions.
// @host            localhost:8080
// @BasePath        /
func main() {
	env := flag.String("env", "", "config environment overlay (dev, prod); defaults to APP_ENV")
	flag.Parse()

	cfg, err := config.Load(*env)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	log, err := applog.New(cfg.Log.Level, cfg.Log.Development)
	if err != nil {
		fmt.Fprintf(os.Stderr, "init logger: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = log.Sync() }()

	initCtx := context.Background()
	shutdownTracing, err := observability.InitTracing(initCtx, observability.TracingConfig{
		Enabled:     cfg.Tracing.Enabled,
		Endpoint:    cfg.Tracing.Endpoint,
		ServiceName: cfg.Tracing.ServiceName,
	})
	if err != nil {
		log.Fatal("init tracing", zap.Error(err))
	}
	defer func() { _ = shutdownTracing(context.Background()) }()

	gdb, err := db.Open(db.PoolConfig{
		DSN:             cfg.Database.DSN,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	if err != nil {
		log.Fatal("open database", zap.Error(err))
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		log.Fatal("database handle", zap.Error(err))
	}
	defer func() { _ = sqlDB.Close() }()

	accountRepo := accounts.NewRepository(gdb)
	txRepo := transactions.NewRepository(gdb)
	handlerDeps := handlers.NewDeps(
		log,
		gdb,
		accounts.NewService(accountRepo),
		transactions.NewService(accountRepo, txRepo),
	)

	httpServer := &http.Server{
		Addr:         cfg.Server.HTTPAddr,
		Handler:      routes.NewRouter(handlerDeps),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("http server listening", zap.String("addr", cfg.Server.HTTPAddr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http serve", zap.Error(err))
		}
	}()

	<-ctx.Done()
	log.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error("http shutdown", zap.Error(err))
	}
}

package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"folderstructure-go/internal/config"
	"folderstructure-go/internal/database/mongodb"
	"folderstructure-go/internal/database/postgres"
	"folderstructure-go/internal/delivery/http/handlers"
	"folderstructure-go/internal/delivery/http/routes"
	"folderstructure-go/internal/repository"
	"folderstructure-go/internal/usecase"
	"folderstructure-go/pkg/logger"

	"go.uber.org/zap"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("load config: %v", err))
	}

	log, err := logger.New(cfg.Logger.Level, cfg.Server.Environment)
	if err != nil {
		panic(fmt.Sprintf("init logger: %v", err))
	}
	defer func() { _ = log.Sync() }()

	container, err := buildContainer(ctx, cfg)
	if err != nil {
		log.Fatal("bootstrap failed", zap.Error(err))
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()
		if err := container.Close(shutdownCtx); err != nil {
			log.Error("resource close failed", zap.Error(err))
		}
	}()

	router := routes.SetupRouter(cfg, log, container.UserHandler, container.HealthHandler)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           router,
		ReadHeaderTimeout: cfg.Server.ReadHeaderTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("server started", zap.Int("port", cfg.Server.Port), zap.String("env", cfg.Server.Environment))
		if serveErr := srv.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		log.Info("shutdown signal received", zap.String("signal", sig.String()))
	case serveErr := <-errCh:
		log.Error("server failed", zap.Error(serveErr))
	}

	ctxShutdown, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctxShutdown); err != nil {
		log.Error("http server shutdown failed", zap.Error(err))
	}

	log.Info("server exited")
}

type appContainer struct {
	UserHandler   *handlers.UserHandler
	HealthHandler *handlers.HealthHandler
	Close         func(ctx context.Context) error
}

func buildContainer(ctx context.Context, cfg *config.Config) (*appContainer, error) {
	var (
		closeFns []func(context.Context) error
		userRepo usecase.UserRepository
		healthFn func(ctx context.Context) error
	)

	switch cfg.Database.Driver {
	case config.DBDriverPostgres:
		pgClient, err := postgres.New(ctx, cfg)
		if err != nil {
			return nil, err
		}
		closeFns = append(closeFns, pgClient.Close)
		healthFn = pgClient.Ping
		userRepo = repository.NewPostgresUserRepository(pgClient.DB)
	case config.DBDriverMongo:
		mongoClient, err := mongodb.New(ctx, cfg)
		if err != nil {
			return nil, err
		}
		closeFns = append(closeFns, mongoClient.Close)
		healthFn = mongoClient.Ping
		userRepo = repository.NewMongoUserRepository(mongoClient.Database)
	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER: %s", cfg.Database.Driver)
	}

	userUC := usecase.NewUserUsecase(userRepo, cfg.Server.RequestTimeout)
	userHandler := handlers.NewUserHandler(userUC)
	healthHandler := handlers.NewHealthHandler(healthFn)

	return &appContainer{
		UserHandler:   userHandler,
		HealthHandler: healthHandler,
		Close: func(ctx context.Context) error {
			var closeErr error
			for _, fn := range closeFns {
				if err := fn(ctx); err != nil {
					closeErr = errors.Join(closeErr, err)
				}
			}
			return closeErr
		},
	}, nil
}

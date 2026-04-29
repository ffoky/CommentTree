package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"CommentTree/internal/application/service"
	"CommentTree/internal/infrastructure/config"
	httpinfra "CommentTree/internal/infrastructure/http"
	"CommentTree/internal/infrastructure/http/generated"
	repository "CommentTree/internal/infrastructure/repository/postgres"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
	"github.com/wb-go/wbf/zlog"
)

func main() {
	zlog.InitConsole()
	if err := run(); err != nil {
		zlog.Logger.Fatal().Err(err).Msg("run failed")
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	appLogger := logger.NewZerologAdapter("comment-tree", os.Getenv("APP_ENV"))

	db, err := pgxdriver.New(cfg.Database.URL, appLogger)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer db.Close()

	commentRepo := repository.NewCommentRepository(db)
	commentSvc := service.NewCommentService(commentRepo)
	handler := httpinfra.NewHandler(commentSvc)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err = runServer(ctx, cfg, handler); err != nil {
		return fmt.Errorf("server: %w", err)
	}

	return nil
}

func runServer(ctx context.Context, cfg *config.Config, handler *httpinfra.Handler) error {
	engine := ginext.New(cfg.HTTP.GinMode)
	engine.Use(ginext.Logger(), ginext.Recovery())

	generated.RegisterHandlers(engine.Engine, handler)
	engine.Engine.StaticFile("/", "/app/frontend/index.html")
	engine.Engine.Static("/static", "/app/frontend")

	errCh := make(chan error, 1)
	go func() {
		zlog.Logger.Info().Str("addr", cfg.HTTP.Addr).Msg("server starting")
		errCh <- engine.Run(cfg.HTTP.Addr)
	}()

	select {
	case <-ctx.Done():
		zlog.Logger.Info().Msg("server shutting down")
		return nil
	case err := <-errCh:
		return err
	}
}

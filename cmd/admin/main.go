package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/rlawnsxo131/shorty/internal/app/admin"
	"github.com/rlawnsxo131/shorty/internal/infra/logger"
	"github.com/rlawnsxo131/shorty/internal/infra/tz"
)

// @TODO yaml 에서 입력 받도록
func main() {
	if err := tz.SetDefault("Asia/Seoul"); err != nil {
		slog.Error("tz.SetDefault error", slog.Any("err", err))
		os.Exit(1)
	}
	logger.SetDefault(slog.LevelDebug)

	sigCtx, sigCtxCancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	defer sigCtxCancel()

	app, err := admin.New(sigCtx)
	if err != nil {
		slog.Error("admin.New error", slog.Any("err", err))
		os.Exit(1)
	}

	err = app.Run(sigCtx)
	if err != nil {
		slog.Error("app.Run error", slog.Any("err", err))
		os.Exit(1)
	}
}

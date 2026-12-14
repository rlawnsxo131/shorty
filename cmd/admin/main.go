package main

import (
	"log/slog"
	"os"

	"github.com/rlawnsxo131/shorty/internal/app/admin"
	"github.com/rlawnsxo131/shorty/internal/infra/logger"
	"github.com/rlawnsxo131/shorty/internal/infra/tz"
)

// @TODO yaml 에서 입력 받도록
func main() {
	err := tz.SetDefault("Asia/Seoul")
	if err != nil {
		panic(err)
	}
	logger.SetDefault(slog.LevelDebug)

	app, err := admin.New()
	if err != nil {
		slog.Error("admin.New error", slog.Any("err", err))
		panic(err)
	}

	err = app.Run()
	if err != nil {
		slog.Error("app.Run error", slog.Any("err", err))
		os.Exit(1)
	}
}

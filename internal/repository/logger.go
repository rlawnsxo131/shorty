package repository

import (
	"context"
	"log/slog"

	"github.com/rlawnsxo131/shorty/internal/infra/logger"
)

type Logger struct {
	*slog.Logger
}

func NewLogger(lv slog.Leveler) *Logger {
	l := logger.New(logger.Options{
		Level: lv,
		Type:  "SQL",
	})
	return &Logger{
		Logger: l,
	}
}

func (l *Logger) Debug(query string, args ...any) {
	if !l.Logger.Enabled(context.Background(), slog.LevelDebug) {
		return
	}
	l.Logger.Debug("[SQL]",
		slog.String("query", query),
		slog.Any("args", args),
	)
}

package logger

import (
	"log/slog"
	"os"
)

// @TODO yaml 에서 설정하도록
type Options struct {
	Level slog.Leveler
	Type  string
}

func New(opts Options) *slog.Logger {
	l := slog.New(
		slog.NewJSONHandler(
			os.Stdout,
			newDefaultHandlerOptions(opts.Level),
		),
	)

	if opts.Type != "" {
		l = l.With("type", opts.Type)
	}
	return l
}

func SetDefault(lv slog.Leveler) {
	// logrotate 를 위한 multiWriter 필요시
	// multiWriter := io.MultiWriter(os.Stdout, rotateWriter)

	slog.SetDefault(
		slog.New(
			slog.NewJSONHandler(
				os.Stdout,
				newDefaultHandlerOptions(lv),
			),
		),
	)
}

func newDefaultHandlerOptions(lv slog.Leveler) *slog.HandlerOptions {
	opts := slog.HandlerOptions{
		Level: lv,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			isRoot := len(groups) == 0

			if isRoot && a.Key == slog.MessageKey && a.Value.String() == "" {
				return slog.Attr{}
			}

			switch a.Value.Kind() {
			case slog.KindTime:
				if isRoot && a.Key == slog.TimeKey {
					return slog.String(slog.TimeKey, a.Value.Time().Format("2006-01-02 15:04:05.999999999"))
				}
			// µs 형태로 출력되게 만듦
			case slog.KindDuration:
				return slog.String(a.Key, a.Value.Duration().String())
			}

			return a
		},
		// AddSource: true,
	}

	return &opts
}

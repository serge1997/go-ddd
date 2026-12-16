package logger

import (
	"log/slog"
	"os"
	"time"
)

type slogLogger struct {
	logger *slog.Logger
	name   string
}

func New(name string) *slogLogger {
	return &slogLogger{
		name: name,
		logger: slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if a.Key == slog.TimeKey {
					return slog.Attr{
						Key:   "Date",
						Value: slog.AnyValue(time.Now().Format("02/01/2006 15:04:05")),
					}
				}
				if a.Key == slog.MessageKey {
					a.Key = "content"
					if a.Value.String() == "" {
						return slog.Attr{}
					}
				}
				return a
			},
		})),
	}
}

func (l *slogLogger) Info(msg string, args ...any) {
	if len(args) >= 1 {
		l.logger.Info(msg, slog.Group(l.name, args...))
		return
	}
	l.logger.Info(msg)
}

func (l *slogLogger) Warn(msg string, args ...any) {
	if len(args) >= 1 {
		l.logger.Warn(msg, slog.Group(l.name, args...))
		return
	}
	l.logger.Warn(msg)
}

func (l *slogLogger) Error(err error, args ...any) {
	if len(args) >= 1 {
		l.logger.Error(err.Error(), slog.Group(l.name, args...))
		return
	}
	l.logger.Error(err.Error())
}

package log

import (
	"io"
	"log/slog"
	"os"
	"strings"

	kratoslog "github.com/go-kratos/kratos/v3/log"
)

type Options struct {
	Name       string
	Version    string
	Type       string
	Level      string
	FilterKeys []string
	Writer     io.Writer
}

func New(opts Options) *slog.Logger {
	level := slog.LevelInfo
	if opts.Level != "" {
		_ = level.UnmarshalText([]byte(strings.ToLower(opts.Level)))
	}
	handlerOptions := &slog.HandlerOptions{Level: level}
	writer := opts.Writer
	if writer == nil {
		writer = os.Stdout
	}
	var handler slog.Handler
	switch strings.ToLower(opts.Type) {
	case "", "json":
		handler = slog.NewJSONHandler(writer, handlerOptions)
	case "text", "plain", "console":
		handler = slog.NewTextHandler(writer, handlerOptions)
	default:
		handler = slog.NewTextHandler(writer, handlerOptions)
	}
	filters := make([]kratoslog.FilterOption, 0, len(opts.FilterKeys))
	for _, key := range opts.FilterKeys {
		filters = append(filters, kratoslog.FilterKey(key))
	}
	logger := kratoslog.NewLogger(handler, kratoslog.WithFilter(filters...)).With(
		slog.String("service.name", opts.Name), slog.String("service.version", opts.Version),
	)
	slog.SetDefault(logger)
	return logger
}

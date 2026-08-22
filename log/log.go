package log

import (
	"log/slog"
	"os"
	"strings"

	kratoslog "github.com/go-kratos/kratos/v3/log"
)

type Options struct {
	Name       string
	Version    string
	Level      string
	FilterKeys []string
}

func New(opts Options) *slog.Logger {
	level := slog.LevelInfo
	if opts.Level != "" {
		_ = level.UnmarshalText([]byte(strings.ToLower(opts.Level)))
	}
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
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

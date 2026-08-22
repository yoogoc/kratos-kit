package middleware

import (
	"log/slog"

	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/logging"
	"github.com/go-kratos/kratos/v3/middleware/metadata"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"go.opentelemetry.io/otel/trace"
)

func HTTP(logger *slog.Logger, provider trace.TracerProvider) []middleware.Middleware {
	return []middleware.Middleware{
		recovery.Recovery(),
		tracing.Server(tracing.WithTracerProvider(provider)),
		logging.Server(logger),
	}
}

func GRPC(logger *slog.Logger, provider trace.TracerProvider) []middleware.Middleware {
	return []middleware.Middleware{
		recovery.Recovery(),
		metadata.Server(),
		tracing.Server(tracing.WithTracerProvider(provider)),
		logging.Server(logger),
	}
}

// Package telemetry sets up OpenTelemetry traces, metrics, and logs. The standard
// OTEL_* environment variables configure the exporters.
package telemetry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/exporters/autoexport"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
)

// Log categories are instrumentation scope names. The collector routes on them,
// so a rename here needs the same rename in dev/otel-collector/config.yaml.
const (
	categoryApp    = "app"
	categoryAccess = "access"
	categoryAudit  = "audit"
)

const flushTimeout = 10 * time.Second

type Telemetry struct {
	AppLog    *slog.Logger
	AccessLog *slog.Logger
	AuditLog  *slog.Logger
	shutdown  []func(context.Context) error
}

func Setup(ctx context.Context, serviceName string) (*Telemetry, error) {
	res, err := resource.New(ctx,
		resource.WithAttributes(semconv.ServiceName(serviceName)),
		resource.WithTelemetrySDK(),
		resource.WithFromEnv(),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}
	spans, err := autoexport.NewSpanExporter(ctx)
	if err != nil {
		return nil, fmt.Errorf("create span exporter: %w", err)
	}
	metrics, err := autoexport.NewMetricReader(ctx)
	if err != nil {
		return nil, fmt.Errorf("create metric reader: %w", err)
	}
	logs, err := autoexport.NewLogExporter(ctx)
	if err != nil {
		return nil, fmt.Errorf("create log exporter: %w", err)
	}

	tracerProvider := trace.NewTracerProvider(trace.WithResource(res), trace.WithBatcher(spans))
	meterProvider := metric.NewMeterProvider(metric.WithResource(res), metric.WithReader(metrics))
	loggerProvider := log.NewLoggerProvider(
		log.WithResource(res), log.WithProcessor(log.NewBatchProcessor(logs)))

	otel.SetTracerProvider(tracerProvider)
	otel.SetMeterProvider(meterProvider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{}))

	stdout := slog.NewJSONHandler(os.Stdout, nil)
	newLogger := func(category string) *slog.Logger {
		return slog.New(slog.NewMultiHandler(
			otelslog.NewHandler(category, otelslog.WithLoggerProvider(loggerProvider)),
			stdout.WithAttrs([]slog.Attr{slog.String("log.category", category)}),
		))
	}
	return &Telemetry{
		AppLog:    newLogger(categoryApp),
		AccessLog: newLogger(categoryAccess),
		AuditLog:  newLogger(categoryAudit),
		shutdown: []func(context.Context) error{
			// Logs go first, because a lost audit record matters most when the time runs out.
			loggerProvider.Shutdown, tracerProvider.Shutdown, meterProvider.Shutdown,
		},
	}, nil
}

// Shutdown flushes buffered telemetry and gives up after flushTimeout. Call it
// before the process exits. It also works when ctx is already canceled.
func (t *Telemetry) Shutdown(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), flushTimeout)
	defer cancel()
	errs := make([]error, len(t.shutdown))
	for i, shutdown := range t.shutdown {
		errs[i] = shutdown(ctx)
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("flush telemetry: %w", err)
	}
	return nil
}

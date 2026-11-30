package otel

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"

	"backend/internal/config"
)

func Init(ctx context.Context, cfg *config.ObservabilityConfig, serviceName string) (func(context.Context) error, error) {
	if !cfg.Tracing.Enabled && !cfg.Metrics.Enabled {
		return func(context.Context) error { return nil }, nil
	}

	if cfg.Tracing.Enabled && cfg.Tracing.Endpoint == "" {
		return nil, errors.New("tracing enabled but no endpoint configured")
	}
	if cfg.Metrics.Enabled && cfg.Metrics.Endpoint == "" {
		return nil, errors.New("metrics enabled but no endpoint configured")
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
			semconv.ServiceVersionKey.String("1.0.0"),
			semconv.DeploymentEnvironmentKey.String(cfg.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTel resource: %w", err)
	}

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	var shutdowns []func(context.Context) error

	if cfg.Tracing.Enabled {
		opts := []otlptracegrpc.Option{
			otlptracegrpc.WithEndpoint(cfg.Tracing.Endpoint),
		}
		if cfg.Tracing.Insecure {
			opts = append(opts, otlptracegrpc.WithInsecure())
		}
		exporter, traceErr := otlptrace.New(ctx, otlptracegrpc.NewClient(opts...))
		if traceErr != nil {
			return nil, fmt.Errorf("failed to create OTLP trace exporter: %w", traceErr)
		}
		tp := sdktrace.NewTracerProvider(
			sdktrace.WithBatcher(exporter,
				sdktrace.WithBatchTimeout(5*time.Second),
				sdktrace.WithMaxExportBatchSize(512),
			),
			sdktrace.WithResource(res),
			sdktrace.WithSampler(sdktrace.TraceIDRatioBased(cfg.Tracing.SampleRate)),
		)
		otel.SetTracerProvider(tp)
		shutdowns = append(shutdowns, tp.Shutdown)
	}

	if cfg.Metrics.Enabled {
		opts := []otlpmetricgrpc.Option{
			otlpmetricgrpc.WithEndpoint(cfg.Metrics.Endpoint),
		}
		if cfg.Metrics.Insecure {
			opts = append(opts, otlpmetricgrpc.WithInsecure())
		}
		exporter, metricErr := otlpmetricgrpc.New(ctx, opts...)
		if metricErr != nil {
			return nil, fmt.Errorf("failed to create OTLP metric exporter: %w", metricErr)
		}
		interval := cfg.Metrics.Interval
		if interval <= 0 {
			interval = 15 * time.Second
		}
		mp := sdkmetric.NewMeterProvider(
			sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exporter,
				sdkmetric.WithInterval(interval),
			)),
			sdkmetric.WithResource(res),
		)
		otel.SetMeterProvider(mp)
		shutdowns = append(shutdowns, mp.Shutdown)
	}

	shutdown := func(ctx context.Context) error {
		var errs []error
		for _, s := range shutdowns {
			if shutdownErr := s(ctx); shutdownErr != nil {
				errs = append(errs, shutdownErr)
			}
		}
		if len(errs) > 0 {
			return errors.Join(errs...)
		}
		return nil
	}
	return shutdown, nil
}

func Meter(name string) metric.Meter {
	return otel.Meter(name)
}

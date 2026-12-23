package obs

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.20.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

// Reference: https://grafana.com/docs/grafana-cloud/monitor-applications/application-observability/instrument/go/
func SetupOTELTracer(ctx context.Context, serviceName string) (func(context.Context) error, error) {
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	exporter, err := otlptrace.New(ctx, otlptracehttp.NewClient())
	if err != nil {
		return nil, err
	}
	return setupTracer(exporter, serviceName)
}

// registers a batching tracer provider over exporter as the global one and returns its shutdown
func setupTracer(exporter trace.SpanExporter, serviceName string) (func(context.Context) error, error) {
	res, err := NewResource(context.Background(), serviceName)
	if err != nil {
		return nil, err
	}

	tracerProvider := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(res),
	)
	otel.SetTracerProvider(tracerProvider)
	// the provider's shutdown flushes the batcher before it shuts the exporter down
	return tracerProvider.Shutdown, nil
}

// NewResource describes the running service. traces and logs share it, so a backend can match them
func NewResource(ctx context.Context, serviceName string) (*resource.Resource, error) {
	return resource.New(
		ctx,
		resource.WithOS(),
		resource.WithTelemetrySDK(),
		resource.WithHost(),
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
		),
	)
}

func RecordError(ctx context.Context, err error, description string) {
	span := oteltrace.SpanFromContext(ctx)
	span.RecordError(err)
	if description == "" {
		description = err.Error()
	}
	span.SetStatus(codes.Error, description)
}

func ErrorField(err error) slog.Attr {
	return slog.Any("error", err)
}

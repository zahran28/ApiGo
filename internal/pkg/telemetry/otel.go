package telemetry

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

// InitTracer initializes an OpenTelemetry TracerProvider with a stdout exporter.
// In a production environment, this should be swapped with an OTLP exporter
// (e.g. Jaeger, Honeycomb, or OpenTelemetry Collector).
func InitTracer(serviceID string) (func(context.Context) error, error) {
	// 1. Create the exporter (STDOUT for local observability as per Phase 4)
	exporter, err := stdouttrace.New(
		stdouttrace.WithWriter(io.Discard), // Using Discard to avoid noisy logs unless needed
		stdouttrace.WithPrettyPrint(),
	)
	
	// If the user actually wants to see traces in the console, we can swap io.Discard with os.Stdout
	if os.Getenv("DEBUG_TRACES") == "true" {
		exporter, _ = stdouttrace.New(stdouttrace.WithPrettyPrint())
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create trace exporter: %w", err)
	}

	// 2. Create the resource
	res, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			"", // Omit conflicting SchemaURL
			semconv.ServiceName(serviceID),
			semconv.ServiceVersion("1.0.0"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// 3. Create the TraceProvider
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()), // Always sample for dev/demo; use ParentBased(AlwaysOff) for high-scale 500k DAU prod
	)

	// 4. Register the global TracerProvider
	otel.SetTracerProvider(tp)

	slog.Info("OpenTelemetry Tracer initialized", "service_id", serviceID, "exporter", "stdout")

	return tp.Shutdown, nil
}

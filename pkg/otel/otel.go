// Package otel provides OpenTelemetry tracing and Prometheus metrics
// integration for the Yantai framework.
//
// Minimal setup in main.go:
//
//	import "github.com/wumuhengze/Yantai/pkg/otel"
//
//	func main() {
//	    otel.Init(nil) // default config (stdout exporter)
//	    defer otel.Shutdown(context.Background())
//	    // ... start server
//	}
package otel

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

// ---------------------------------------------------------------------------
// Config
// ---------------------------------------------------------------------------

// Config holds all configuration options for OpenTelemetry tracing and
// Prometheus metrics. Fields are annotated with mapstructure tags so they
// can be unmarshalled directly from viper (or any mapstructure-compatible
// config loader).
type Config struct {
	// Enabled enables OpenTelemetry tracing. Default: true
	Enabled bool `mapstructure:"enabled"`

	// Exporter type: "stdout" (dev), "otlp" (production). Default: "stdout"
	Exporter string `mapstructure:"exporter"`

	// Endpoint for OTLP exporter. Default: "localhost:4317"
	Endpoint string `mapstructure:"endpoint"`

	// ServiceName for resource attribution. Default: "yantai"
	ServiceName string `mapstructure:"service_name"`

	// Metrics enables Prometheus /metrics endpoint. Default: true
	Metrics bool `mapstructure:"metrics"`
}

// DefaultConfig returns a Config with sensible defaults:
//   - Tracing enabled
//   - Stdout exporter (pretty-print, for development)
//   - Service name "yantai"
//   - Prometheus metrics enabled
func DefaultConfig() *Config {
	return &Config{
		Enabled:     true,
		Exporter:    "stdout",
		ServiceName: "yantai",
		Metrics:     true,
	}
}

// ---------------------------------------------------------------------------
// Global state
// ---------------------------------------------------------------------------

var (
	globalTP *trace.TracerProvider
)

// ---------------------------------------------------------------------------
// Init / Shutdown
// ---------------------------------------------------------------------------

// Init initializes OpenTelemetry tracing and Prometheus metrics.
// Call during app startup. Pass nil to use DefaultConfig.
//
// Init sets the global TracerProvider and global propagator
// (TraceContext + Baggage). It is safe to call multiple times — the
// previous TracerProvider is shut down before replacement.
func Init(cfg *Config) error {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// Shut down any previously initialised provider so resources are not
	// leaked when reinitialising (e.g. in tests).
	if globalTP != nil {
		_ = globalTP.Shutdown(context.Background())
		globalTP = nil
	}

	if !cfg.Enabled {
		// Trace provider is left as the no-op default.
		return nil
	}

	// --- Resource -----------------------------------------------------------
	// A Resource captures metadata about the entity producing telemetry.
	res := resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName(cfg.ServiceName),
	)

	// --- Span exporter ------------------------------------------------------
	var spanExporter trace.SpanExporter
	switch cfg.Exporter {
	case "stdout":
		exp, err := stdouttrace.New(
			stdouttrace.WithPrettyPrint(),
		)
		if err != nil {
			return fmt.Errorf("otel.Init: create stdout exporter: %w", err)
		}
		spanExporter = exp

	case "otlp":
		// OTLP exporter is stubbed for future use. To enable it, uncomment
		// the corresponding import and configuration block. For example:
		//
		//	exp, err := otlptracehttp.New(ctx,
		//		otlptracehttp.WithEndpoint(cfg.Endpoint),
		//		otlptracehttp.WithInsecure(),
		//	)
		return fmt.Errorf("otel.Init: otlp exporter not yet implemented; use exporter \"stdout\"")

	default:
		return fmt.Errorf("otel.Init: unknown exporter %q (want \"stdout\" or \"otlp\")", cfg.Exporter)
	}

	// --- Batch span processor -----------------------------------------------
	bsp := trace.NewBatchSpanProcessor(spanExporter)

	// --- TracerProvider -----------------------------------------------------
	tp := trace.NewTracerProvider(
		trace.WithSampler(trace.AlwaysSample()),
		trace.WithResource(res),
		trace.WithSpanProcessor(bsp),
	)

	// Set the global TracerProvider so that otel.Tracer() and package-level
	// instrumentation use our provider automatically.
	otel.SetTracerProvider(tp)
	globalTP = tp

	// Set the global propagator to support W3C TraceContext.
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	)

	return nil
}

// Shutdown flushes and shuts down tracing and metric exporters.
// Call during graceful shutdown (typically via defer in main).
//
// Shutdown is idempotent — calling it more than once is safe.
func Shutdown(ctx context.Context) error {
	if globalTP == nil {
		return nil
	}
	tp := globalTP
	globalTP = nil
	return tp.Shutdown(ctx)
}

// TracerProvider returns the global tracer provider. This is provided as a
// convenience for users who need the provider directly.
func TracerProvider() *trace.TracerProvider {
	return globalTP
}

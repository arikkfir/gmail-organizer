package otel

import (
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestInitOtelProviderWithoutEndpoint(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	shutdown, err := InitOtelProvider(t.Context(), "worker")
	if err != nil {
		t.Fatalf("InitOtelProvider = %v, want no error", err)
	}
	defer shutdown()
	if _, exports := otel.GetTracerProvider().(*sdktrace.TracerProvider); exports {
		t.Error("traces are exported without an endpoint")
	}
}

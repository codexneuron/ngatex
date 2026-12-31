package monitoring

import (
	"context"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func TestInMemTraceExporter(t *testing.T) {
	// Initialize tracing for testing
	InitTracing()

	tr := otel.GetTracerProvider().Tracer("test")
	ctx, span := tr.Start(context.Background(), "gateway.request",
		trace.WithAttributes(
			attribute.String("http.method", "GET"),
			attribute.String("http.target", "/api/test"),
			attribute.Int64("http.status_code", 200),
		),
	)
	
	// Child span
	_, childSpan := tr.Start(ctx, "feature:rate_limit")
	time.Sleep(10 * time.Millisecond)
	childSpan.End()

	span.End()

	// Traces should be flushed immediately due to WithSyncer
	traces := GlobalExporter.GetTraces()
	if len(traces) == 0 {
		t.Fatal("expected at least 1 trace to be collected, got 0")
	}

	foundRoot := false
	for _, trRecord := range traces {
		if trRecord.Path == "/api/test" {
			foundRoot = true
			if trRecord.Method != "GET" {
				t.Errorf("expected Method GET, got %s", trRecord.Method)
			}
			if trRecord.Status != 200 {
				t.Errorf("expected Status 200, got %d", trRecord.Status)
			}
			if len(trRecord.Spans) < 2 {
				t.Errorf("expected at least 2 spans, got %d", len(trRecord.Spans))
			}
		}
	}
	if !foundRoot {
		t.Error("could not find request trace for /api/test")
	}
}

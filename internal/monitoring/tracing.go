package monitoring

import (
	"context"
	"net/http"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// GlobalTracer is the default OTel tracer for NGateX.
var GlobalTracer trace.Tracer

// GlobalExporter stores recent request traces for dashboard visualization.
var GlobalExporter *InMemTraceExporter

func init() {
	GlobalTracer = otel.Tracer("ngatex-gateway")
	GlobalExporter = NewInMemTraceExporter(100)
}

// SpanRecord represents a individual span within a trace.
type SpanRecord struct {
	Name       string            `json:"name"`
	StartMs    int64             `json:"start_ms"`
	DurationMs int64             `json:"duration_ms"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

// TraceRecord contains metadata and timeline spans for a full request trace.
type TraceRecord struct {
	TraceID    string       `json:"trace_id"`
	Timestamp  time.Time    `json:"timestamp"`
	Path       string       `json:"path"`
	Method     string       `json:"method"`
	Status     int          `json:"status"`
	DurationMs int64        `json:"duration_ms"`
	Spans      []SpanRecord `json:"spans"`
}

// InMemTraceExporter implements sdktrace.Exporter to buffer completed traces in memory.
type InMemTraceExporter struct {
	mu         sync.RWMutex
	traces     map[string]*TraceRecord
	traceOrder []string
	maxTraces  int
}

// NewInMemTraceExporter creates a new in-memory trace exporter.
func NewInMemTraceExporter(maxTraces int) *InMemTraceExporter {
	return &InMemTraceExporter{
		traces:     make(map[string]*TraceRecord),
		maxTraces:  maxTraces,
	}
}

// ExportSpans records finished spans into the buffer.
func (e *InMemTraceExporter) ExportSpans(ctx context.Context, spans []sdktrace.ReadOnlySpan) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, s := range spans {
		tid := s.SpanContext().TraceID().String()
		rec, ok := e.traces[tid]
		if !ok {
			if len(e.traceOrder) >= e.maxTraces {
				oldest := e.traceOrder[0]
				e.traceOrder = e.traceOrder[1:]
				delete(e.traces, oldest)
			}
			rec = &TraceRecord{
				TraceID:   tid,
				Timestamp: s.StartTime(),
				Spans:     []SpanRecord{},
			}
			e.traces[tid] = rec
			e.traceOrder = append(e.traceOrder, tid)
		}

		// Extract request metadata if it is the root span
		if !s.Parent().IsValid() {
			for _, attr := range s.Attributes() {
				switch attr.Key {
				case "http.target", "http.path":
					rec.Path = attr.Value.AsString()
				case "http.method":
					rec.Method = attr.Value.AsString()
				case "http.status_code":
					rec.Status = int(attr.Value.AsInt64())
				}
			}
			rec.DurationMs = s.EndTime().Sub(s.StartTime()).Milliseconds()
		}

		attrs := make(map[string]string)
		for _, attr := range s.Attributes() {
			attrs[string(attr.Key)] = attr.Value.AsString()
		}

		startMs := s.StartTime().Sub(rec.Timestamp).Milliseconds()
		if startMs < 0 {
			startMs = 0
		}
		rec.Spans = append(rec.Spans, SpanRecord{
			Name:       s.Name(),
			StartMs:    startMs,
			DurationMs: s.EndTime().Sub(s.StartTime()).Milliseconds(),
			Attributes: attrs,
		})
	}
	return nil
}

// Shutdown implements sdktrace.Exporter.
func (e *InMemTraceExporter) Shutdown(ctx context.Context) error {
	return nil
}

// GetTraces returns the slice of recorded traces, sorted from newest to oldest.
func (e *InMemTraceExporter) GetTraces() []TraceRecord {
	e.mu.RLock()
	defer e.mu.RUnlock()

	res := make([]TraceRecord, 0, len(e.traceOrder))
	for i := len(e.traceOrder) - 1; i >= 0; i-- {
		tid := e.traceOrder[i]
		if rec, ok := e.traces[tid]; ok {
			res = append(res, *rec)
		}
	}
	return res
}

// InitTracing sets up the standard global OpenTelemetry trace provider.
func InitTracing() {
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSyncer(GlobalExporter),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
}

// ResponseWriterWrapper intercepts HTTP status code and bytes written for metrics logging.
type ResponseWriterWrapper struct {
	http.ResponseWriter
	StatusCode   int
	BytesWritten int
}

// NewResponseWriterWrapper creates a new wrapper around ResponseWriter.
func NewResponseWriterWrapper(w http.ResponseWriter) *ResponseWriterWrapper {
	return &ResponseWriterWrapper{
		ResponseWriter: w,
		StatusCode:     http.StatusOK, // default to 200 OK
	}
}

// WriteHeader captures the HTTP status code.
func (w *ResponseWriterWrapper) WriteHeader(code int) {
	w.StatusCode = code
	w.ResponseWriter.WriteHeader(code)
}

// Write captures the number of bytes written.
func (w *ResponseWriterWrapper) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	w.BytesWritten += n
	return n, err
}

// Middleware creates a root trace span and records Prometheus metrics.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Start root request trace span
		ctx, span := GlobalTracer.Start(r.Context(), "gateway.request",
			trace.WithAttributes(
				attribute.String("http.method", r.Method),
				attribute.String("http.target", r.URL.Path),
			),
		)
		defer span.End()

		wrapper := NewResponseWriterWrapper(w)
		next.ServeHTTP(wrapper, r.WithContext(ctx))

		duration := time.Since(start)

		// Record the response code
		span.SetAttributes(attribute.Int64("http.status_code", int64(wrapper.StatusCode)))

		// Get route ID from context
		routeID := ""
		if val := r.Context().Value("ngatex.route_id"); val != nil {
			routeID = val.(string)
		}

		// Save request metrics
		GlobalRequestRegistry.RecordRequest(routeID, r.Method, wrapper.StatusCode, duration)
	})
}

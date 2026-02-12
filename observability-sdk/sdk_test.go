package observabilitysdk

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestFullFlow(t *testing.T) {
	var buf bytes.Buffer
	exporter := NewConsoleExporter(&buf)

	config := Config{
		ServiceName:     "test-service",
		TraceSampleRate: 1.0,
		ExportInterval:  100 * time.Millisecond,
	}

	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("failed to create SDK: %v", err)
	}
	sdk.AddExporter(exporter)

	tracer := sdk.Tracer("default")
	ctx := context.Background()

	// Start Span
	span, _ := tracer.StartSpan(ctx, "root-span")
	span.SetAttributes(map[string]interface{}{"user_id": "123"})
	span.AddEvent("something_happened", map[string]interface{}{"details": "foo"})
	
	// Simulate work
	time.Sleep(10 * time.Millisecond)
	
	span.End()

	// Trigger export via shutdown
	err = sdk.Shutdown(context.Background())
	if err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}

	// Verify output
	output := buf.String()
	if output == "" {
		t.Fatal("expected output, got empty")
	}

	// Simple string checks (in a real test we might decode JSON)
	if !strings.Contains(output, "root-span") {
		t.Errorf("output does not contain span name: %s", output)
	}
	if !strings.Contains(output, "user_id") {
		t.Errorf("output does not contain attribute: %s", output)
	}
	if !strings.Contains(output, "something_happened") {
		t.Errorf("output does not contain event: %s", output)
	}
	
	// Check structure by unmarshaling
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(output), &data); err != nil {
		t.Fatalf("failed to unmarshal output: %v", err)
	}
	
	traces, ok := data["traces"].([]interface{})
	if !ok {
		t.Fatal("traces field missing or not a list")
	}
	if len(traces) != 1 {
		t.Errorf("expected 1 trace, got %d", len(traces))
	}
}

func TestNewSDK(t *testing.T) {
	config := Config{
		ServiceName: "test-service",
		TraceSampleRate: 1.0,
		MetricInterval: 10 * time.Second,
	}
	
	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("failed to create SDK: %v", err)
	}
	
	if sdk == nil {
		t.Fatal("SDK is nil")
	}
}

func TestTracer(t *testing.T) {
	config := Config{
		ServiceName: "test-service",
	}
	
	sdk, _ := NewSDK(config)
	defer sdk.Shutdown(context.Background())
	
	tracer := sdk.Tracer("default")
	if tracer == nil {
		t.Fatal("tracer is nil")
	}
	
	ctx := context.Background()
	span, newCtx := tracer.StartSpan(ctx, "test-span", WithSpanKind(SpanKindServer))
	
	if span == nil {
		t.Fatal("span is nil")
	}
	
	if newCtx == nil {
		t.Fatal("context is nil")
	}
	
	span.SetAttributes(map[string]interface{}{"key": "value"})
	span.SetStatus(StatusCodeOK, "")
	span.End()
}

func TestMeter(t *testing.T) {
	config := Config{
		ServiceName: "test-service",
	}
	
	sdk, _ := NewSDK(config)
	defer sdk.Shutdown(context.Background())
	
	meter := sdk.Meter("default")
	if meter == nil {
		t.Fatal("meter is nil")
	}
	
	counter := meter.Counter("test_counter")
	if counter == nil {
		t.Fatal("counter is nil")
	}
	
	counter.Add(context.Background(), 1, map[string]string{})
}

func TestLogger(t *testing.T) {
	config := Config{
		ServiceName: "test-service",
		LogLevel: "info",
	}
	
	sdk, _ := NewSDK(config)
	defer sdk.Shutdown(context.Background())
	
	logger := sdk.Logger("default")
	if logger == nil {
		t.Fatal("logger is nil")
	}
	
	logger.Info("test message", map[string]interface{}{"key": "value"})
	logger.Error("error message", map[string]interface{}{"error": "test"})
}

func TestInstrumentHTTPHandler(t *testing.T) {
	config := Config{
		ServiceName: "test-service",
	}
	
	sdk, _ := NewSDK(config)
	defer sdk.Shutdown(context.Background())
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	
	instrumentedHandler := sdk.InstrumentHTTPHandler(handler)
	
	if instrumentedHandler == nil {
		t.Fatal("instrumented handler is nil")
	}
}

func TestPropagation(t *testing.T) {
	config := Config{ServiceName: "test-service"}
	sdk, _ := NewSDK(config)
	defer sdk.Shutdown(context.Background())
	tracer := sdk.Tracer("default")

	// 1. Start a root span
	ctx := context.Background()
	span, ctx := tracer.StartSpan(ctx, "root")
	
	// 2. Inject into headers
	headers := http.Header{}
	tracer.Inject(ctx, headers)
	
	traceParent := headers.Get("traceparent")
	if traceParent == "" {
		t.Fatal("traceparent header not set")
	}
	
	// 3. Extract from headers into new context
	newCtx := tracer.Extract(context.Background(), headers)
	
	// 4. Start child span from extracted context
	childSpan, _ := tracer.StartSpan(newCtx, "child")
	
	// Verify IDs
	rootSpan := span.(*defaultSpan)
	child := childSpan.(*defaultSpan)
	
	if child.traceID != rootSpan.traceID {
		t.Errorf("trace ID mismatch: expected %s, got %s", rootSpan.traceID, child.traceID)
	}
	if child.parentID != rootSpan.spanID {
		t.Errorf("parent ID mismatch: expected %s, got %s", rootSpan.spanID, child.parentID)
	}
	
	span.End()
	childSpan.End()
}

func BenchmarkTracer(b *testing.B) {
	config := Config{
		ServiceName: "bench-service",
	}
	
	sdk, _ := NewSDK(config)
	defer sdk.Shutdown(context.Background())
	
	tracer := sdk.Tracer("default")
	ctx := context.Background()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		span, _ := tracer.StartSpan(ctx, "test")
		span.End()
	}
}

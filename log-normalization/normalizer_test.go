package lognormalization

import (
	"encoding/json"
	"testing"
)

func TestJSONParsing(t *testing.T) {
	normalizer := NewNormalizer(nil)
	
	jsonLog := `{"timestamp":"2026-01-05T10:00:00Z","level":"info","message":"Test message","service":"api","trace_id":"abc123"}`
	
	entry, err := normalizer.Normalize(jsonLog)
	if err != nil {
		t.Fatalf("Failed to normalize JSON log: %v", err)
	}
	
	if entry.Level != "info" {
		t.Errorf("Expected level 'info', got '%s'", entry.Level)
	}
	
	if entry.Message != "Test message" {
		t.Errorf("Expected message 'Test message', got '%s'", entry.Message)
	}
	
	if entry.TraceID != "abc123" {
		t.Errorf("Expected trace_id 'abc123', got '%s'", entry.TraceID)
	}
}

func TestSyslogParsing(t *testing.T) {
	normalizer := NewNormalizer(nil)
	
	syslogLine := `<134>Jan  5 10:00:00 hostname myapp: Test syslog message`
	
	entry, err := normalizer.Normalize(syslogLine)
	if err != nil {
		t.Fatalf("Failed to normalize syslog: %v", err)
	}
	
	if entry.Service != "myapp" {
		t.Errorf("Expected service 'myapp', got '%s'", entry.Service)
	}
	
	if entry.Message != "Test syslog message" {
		t.Errorf("Expected message 'Test syslog message', got '%s'", entry.Message)
	}
}

func TestCEFParsing(t *testing.T) {
	normalizer := NewNormalizer(nil)
	
	cefLog := `CEF:0|Vendor|Product|1.0|100|Test Event|5|src=192.168.1.1 dst=10.0.0.1`
	
	entry, err := normalizer.Normalize(cefLog)
	if err != nil {
		t.Fatalf("Failed to normalize CEF log: %v", err)
	}
	
	if entry.Message != "Test Event" {
		t.Errorf("Expected message 'Test Event', got '%s'", entry.Message)
	}
	
	if entry.Level != "warning" {
		t.Errorf("Expected level 'warning', got '%s'", entry.Level)
	}
}

func TestSchemaValidation(t *testing.T) {
	schema := &Schema{
		RequiredFields: []string{"user_id", "action"},
		FieldTypes: map[string]string{
			"user_id": "int",
			"action":  "string",
		},
	}
	
	normalizer := NewNormalizer(schema)
	
	// Valid log
	validLog := `{"timestamp":"2026-01-05T10:00:00Z","level":"info","message":"Test","user_id":123,"action":"login"}`
	_, err := normalizer.Normalize(validLog)
	if err != nil {
		t.Errorf("Valid log should not fail validation: %v", err)
	}
	
	// Missing required field
	invalidLog := `{"timestamp":"2026-01-05T10:00:00Z","level":"info","message":"Test","action":"login"}`
	_, err = normalizer.Normalize(invalidLog)
	if err == nil {
		t.Error("Expected validation error for missing required field")
	}
}

func TestPipelineProcessing(t *testing.T) {
	normalizer := NewNormalizer(nil)
	
	// Create pipeline with enrichment
	pipeline := &Pipeline{
		name: "test-pipeline",
		transformers: []Transformer{
			NewFieldEnrichmentTransformer(map[string]interface{}{
				"environment": "production",
				"region":      "us-east-1",
			}),
		},
		filters: []Filter{
			NewLevelFilter("info"),
		},
	}
	
	normalizer.AddPipeline(pipeline)
	
	jsonLog := `{"timestamp":"2026-01-05T10:00:00Z","level":"info","message":"Test"}`
	entry, err := normalizer.Normalize(jsonLog)
	if err != nil {
		t.Fatalf("Failed to process pipeline: %v", err)
	}
	
	if entry.Fields["environment"] != "production" {
		t.Error("Expected environment field to be enriched")
	}
	
	if entry.Fields["region"] != "us-east-1" {
		t.Error("Expected region field to be enriched")
	}
}

func TestLevelFilter(t *testing.T) {
	filter := NewLevelFilter("warning")
	
	infoEntry := &LogEntry{Level: "info"}
	if filter.ShouldProcess(infoEntry) {
		t.Error("Info log should be filtered when min level is warning")
	}
	
	errorEntry := &LogEntry{Level: "error"}
	if !filter.ShouldProcess(errorEntry) {
		t.Error("Error log should pass when min level is warning")
	}
}

func BenchmarkJSONParsing(b *testing.B) {
	normalizer := NewNormalizer(nil)
	jsonLog := `{"timestamp":"2026-01-05T10:00:00Z","level":"info","message":"Benchmark message","service":"api","trace_id":"abc123"}`
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		normalizer.Normalize(jsonLog)
	}
}

func BenchmarkJSONMarshaling(b *testing.B) {
	data := map[string]interface{}{
		"timestamp": "2026-01-05T10:00:00Z",
		"level":     "info",
		"message":   "Benchmark message",
		"service":   "api",
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		json.Marshal(data)
	}
}

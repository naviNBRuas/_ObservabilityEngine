package apmtracer

import (
	"context"
	"testing"
	"time"
)

func TestNewAPM(t *testing.T) {
	config := Config{
		ServiceName: "test-service",
	}
	
	apm, err := NewAPM(config)
	if err != nil {
		t.Fatalf("failed to create APM: %v", err)
	}
	
	defer apm.Shutdown(context.Background())
	
	if apm == nil {
		t.Fatal("APM is nil")
	}
}

func TestStartTransaction(t *testing.T) {
	config := Config{
		ServiceName: "test-service",
	}
	
	apm, _ := NewAPM(config)
	defer apm.Shutdown(context.Background())
	
	tx := apm.StartTransaction("test-request", "http")
	
	if tx == nil {
		t.Fatal("transaction is nil")
	}
	
	if tx.ID == "" {
		t.Fatal("transaction ID is empty")
	}
	
	tx.End()
	
	if tx.Duration == 0 {
		t.Fatal("transaction duration not set")
	}
}

func TestSpanCreation(t *testing.T) {
	config := Config{
		ServiceName: "test-service",
	}
	
	apm, _ := NewAPM(config)
	defer apm.Shutdown(context.Background())
	
	tx := apm.StartTransaction("test", "http")
	span := tx.StartSpan("db-query", "db", "postgresql")
	
	if span == nil {
		t.Fatal("span is nil")
	}
	
	span.SetDBContext("mydb", "SELECT * FROM users", "postgresql", 10)
	span.End()
}

func TestCaptureError(t *testing.T) {
	config := Config{
		ServiceName: "test-service",
	}
	
	apm, _ := NewAPM(config)
	defer apm.Shutdown(context.Background())
	
	tx := apm.StartTransaction("test", "http")
	
	err := &testError{msg: "test error"}
	apm.CaptureError(err, tx)
	
	tx.End()
}

func TestTransactionStats(t *testing.T) {
	config := Config{
		ServiceName: "test-service",
	}
	
	apm, _ := NewAPM(config)
	defer apm.Shutdown(context.Background())
	
	tx := apm.StartTransaction("test-request", "http")
	time.Sleep(10 * time.Millisecond)
	tx.End()
	
	apm.updateTransactionStats(tx)
	
	stats := apm.GetTransactionStats("test-request")
	
	if stats == nil {
		t.Fatal("stats is nil")
	}
	
	if stats.Count != 1 {
		t.Errorf("expected count 1, got %d", stats.Count)
	}
}

func BenchmarkTransaction(b *testing.B) {
	config := Config{
		ServiceName: "bench-service",
	}
	
	apm, _ := NewAPM(config)
	defer apm.Shutdown(context.Background())
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tx := apm.StartTransaction("test", "http")
		tx.End()
	}
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

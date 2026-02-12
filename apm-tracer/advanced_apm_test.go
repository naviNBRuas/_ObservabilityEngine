package apmtracer

import (
	"context"
	"testing"
	"time"
)

func TestAdvancedAPMEngine(t *testing.T) {
	config := Config{
		ServiceName: "advanced-service",
	}
	
	baseAPM, err := NewAPM(config)
	if err != nil {
		t.Fatalf("failed to create base APM: %v", err)
	}
	defer baseAPM.Shutdown(context.Background())
	
	engine := NewAdvancedAPMEngine(baseAPM)
	if engine == nil {
		t.Fatal("AdvancedAPMEngine is nil")
	}
	
	engine.Start()
	defer engine.Shutdown()
	
	// Allow some time for metrics collection
	time.Sleep(100 * time.Millisecond)
	
	stats := engine.GetStats()
	if stats == nil {
		t.Fatal("stats are nil")
	}
	
	// Check resource monitor
	engine.resourceMonitor.Collect()
	engine.resourceMonitor.mu.RLock()
	memUsage := engine.resourceMonitor.memoryMetrics.HeapAllocated
	engine.resourceMonitor.mu.RUnlock()
	
	if memUsage == 0 {
		t.Log("Warning: HeapAllocated is 0, which might be expected in clean test env but unusual")
	}
}

func TestDistributedTracing(t *testing.T) {
	engine := NewAdvancedAPMEngine(nil) // Base APM not strictly needed for this unit test
	
	ctx := context.Background()
	carrier := map[string]string{}
	
	tc, err := engine.distributedTracing.Extract(ctx, carrier)
	if err != nil {
		t.Errorf("Extract failed: %v", err)
	}
	
	if tc == nil {
		t.Fatal("TraceContext is nil")
	}
	
	err = engine.distributedTracing.Inject(tc, carrier)
	if err != nil {
		t.Errorf("Inject failed: %v", err)
	}
}

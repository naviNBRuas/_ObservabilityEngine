package correlation

import (
	"testing"
	"time"
)

func TestNewCorrelationEngine(t *testing.T) {
	config := Config{
		EnableAutoCorrelation: true,
		CorrelationThreshold:  0.7,
	}
	
	engine := NewCorrelationEngine(config)
	
	if engine == nil {
		t.Fatal("engine is nil")
	}
}

func TestAddSignal(t *testing.T) {
	engine := NewCorrelationEngine(Config{})
	
	signal := &Signal{
		ID:        "sig_1",
		Name:      "cpu_usage",
		Type:      "metric",
		Source:    "host1",
		Timestamp: time.Now(),
		Value:     75.5,
		Tags:      make(map[string]string),
	}
	
	err := engine.AddSignal(signal)
	if err != nil {
		t.Fatalf("unexpected error adding signal: %v", err)
	}
	
	// Try to correlate (should work even with one signal)
	results, err := engine.CorrelateSignals([]string{"sig_1"})
	if err != nil {
		t.Fatalf("unexpected error correlating signals: %v", err)
	}
	if results == nil {
		t.Fatal("correlation results is nil")
	}
}

func TestAddInvalidSignal(t *testing.T) {
	engine := NewCorrelationEngine(Config{})
	
	// Test nil signal
	err := engine.AddSignal(nil)
	if err == nil {
		t.Error("expected error when adding nil signal")
	}
	
	// Test empty ID
	signal := &Signal{
		ID:   "",
		Name: "invalid",
	}
	err = engine.AddSignal(signal)
	if err == nil {
		t.Error("expected error when adding signal with empty ID")
	}
}

func TestDependencyTracking(t *testing.T) {
	engine := NewCorrelationEngine(Config{})
	
	dep := &ServiceDependency{
		Source:      "service_a",
		Destination: "service_b",
		Type:        "http",
		AvgLatency:  100 * time.Millisecond,
		ErrorRate:   0.01,
		IsHealthy:   true,
	}
	
	err := engine.AddServiceDependency(dep)
	if err != nil {
		t.Fatalf("unexpected error adding dependency: %v", err)
	}
	
	graph := engine.GetDependencyGraph()
	
	if graph == nil {
		t.Fatal("graph is nil")
	}
	
	if len(graph.Edges) != 1 {
		t.Errorf("expected 1 dependency, got %d", len(graph.Edges))
	}
}

func TestAddInvalidDependency(t *testing.T) {
	engine := NewCorrelationEngine(Config{})
	
	// Test nil dependency
	err := engine.AddServiceDependency(nil)
	if err == nil {
		t.Error("expected error when adding nil dependency")
	}
	
	// Test empty source/dest
	dep := &ServiceDependency{
		Source: "",
		Destination: "dest",
	}
	err = engine.AddServiceDependency(dep)
	if err == nil {
		t.Error("expected error when adding dependency with empty source")
	}
}

func TestRootCauseAnalysis(t *testing.T) {
	engine := NewCorrelationEngine(Config{})
	
	signals := []*Signal{
		{
			ID:     "sig_1",
			Name:   "error_rate",
			Source: "api_service",
			Value:  0.05,
		},
		{
			ID:     "sig_2",
			Name:   "db_connection_pool",
			Source: "database",
			Value:  100,
		},
	}
	
	analysis := engine.AnalyzeRootCause("inc_1", "api_error", signals)
	
	if analysis == nil {
		t.Fatal("analysis is nil")
	}
	
	if analysis.IncidentID != "inc_1" {
		t.Errorf("expected inc_1, got %s", analysis.IncidentID)
	}
}

func TestGetServiceHealth(t *testing.T) {
	engine := NewCorrelationEngine(Config{})
	
	dep := &ServiceDependency{
		Source:      "service_a",
		Destination: "service_b",
		Type:        "http",
		IsHealthy:   true,
		ErrorRate:   0.01,
	}
	
	err := engine.AddServiceDependency(dep)
	if err != nil {
		t.Fatalf("unexpected error adding dependency: %v", err)
	}
	
	health := engine.GetServiceHealth()
	
	if health == nil {
		t.Fatal("health is nil")
	}
}

func TestAnomalyCorrelation(t *testing.T) {
	engine := NewCorrelationEngine(Config{})
	correlator := NewAnomalyCorrelator(engine)
	
	anomaly := AnomalyEvent{
		ID:        "anom_1",
		Timestamp: time.Now(),
		Severity:  "high",
		Deviation: 3.5,
	}
	
	correlator.RecordAnomaly(anomaly)
	
	anomaly2 := AnomalyEvent{
		ID:        "anom_2",
		Timestamp: time.Now().Add(30 * time.Second),
		Severity:  "high",
		Deviation: 3.2,
	}
	
	correlator.RecordAnomaly(anomaly2)
	
	groups := correlator.FindCorrelatedAnomalies()
	
	if groups == nil {
		t.Fatal("groups is nil")
	}
}

func BenchmarkCorrelation(b *testing.B) {
	engine := NewCorrelationEngine(Config{
		CorrelationThreshold: 0.7,
	})
	
	// Add test signals
	for i := 0; i < 10; i++ {
		signal := &Signal{
			ID:        "sig_" + string(rune(i)),
			Name:      "metric",
			Value:     float64(i * 10),
			Timestamp: time.Now(),
			Tags:      make(map[string]string),
		}
		engine.AddSignal(signal)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.CorrelateSignals([]string{"sig_0", "sig_1", "sig_2"})
	}
}
package metricspipeline

import (
	"sync"
	"testing"
	"time"
)

func TestPipelineIngestion(t *testing.T) {
	config := &Config{
		BufferSize:      1000,
		FlushInterval:   100 * time.Millisecond,
		MaxBatchSize:    100,
		NumWorkers:      2,
		EnableDownsample: false,
	}
	
	pipeline := NewPipeline(config)
	defer pipeline.Close()
	
	// Add test backend
	backend := &TestBackend{metrics: make([]*Metric, 0)}
	pipeline.AddBackend(backend)
	
	// Ingest test metrics
	for i := 0; i < 10; i++ {
		err := pipeline.Ingest(&Metric{
			Name:  "test_metric",
			Type:  Counter,
			Value: float64(i),
			Labels: map[string]string{
				"service": "test",
			},
		})
		if err != nil {
			t.Fatalf("Failed to ingest metric: %v", err)
		}
	}
	
	// Wait for processing
	time.Sleep(200 * time.Millisecond)
	
	metrics := backend.GetMetrics()
	if len(metrics) == 0 {
		t.Error("No metrics were written to backend")
	}
}

func TestAggregator(t *testing.T) {
	agg := NewAggregator(1 * time.Second)
	
	// Add some metrics
	agg.Add(&Metric{Name: "test", Value: 10.0})
	agg.Add(&Metric{Name: "test", Value: 20.0})
	agg.Add(&Metric{Name: "test", Value: 5.0})
	
	// Flush
	aggregated := agg.Flush()
	
	if len(aggregated) == 0 {
		t.Error("No aggregated metrics returned")
	}
	
	// Verify aggregation
	var count, sum, min, max float64
	for _, m := range aggregated {
		switch {
		case len(m.Name) > 6 && m.Name[len(m.Name)-6:] == "_count":
			count = m.Value
		case len(m.Name) > 4 && m.Name[len(m.Name)-4:] == "_sum":
			sum = m.Value
		case len(m.Name) > 4 && m.Name[len(m.Name)-4:] == "_min":
			min = m.Value
		case len(m.Name) > 4 && m.Name[len(m.Name)-4:] == "_max":
			max = m.Value
		}
	}
	
	if count != 3 {
		t.Errorf("Expected count=3, got %f", count)
	}
	if sum != 35.0 {
		t.Errorf("Expected sum=35, got %f", sum)
	}
	if min != 5.0 {
		t.Errorf("Expected min=5, got %f", min)
	}
	if max != 20.0 {
		t.Errorf("Expected max=20, got %f", max)
	}
}

func BenchmarkIngestion(b *testing.B) {
	config := &Config{
		BufferSize:      10000,
		FlushInterval:   1 * time.Second,
		MaxBatchSize:    1000,
		NumWorkers:      4,
		EnableDownsample: false,
	}
	
	pipeline := NewPipeline(config)
	defer pipeline.Close()
	pipeline.AddBackend(&TestBackend{})
	
	metric := &Metric{
		Name:  "benchmark_metric",
		Type:  Counter,
		Value: 1.0,
		Labels: map[string]string{
			"service": "bench",
		},
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pipeline.Ingest(metric)
	}
}

// TestBackend for testing
type TestBackend struct {
	metrics []*Metric
	mu      sync.Mutex
}

func (b *TestBackend) Write(metrics []*Metric) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.metrics = append(b.metrics, metrics...)
	return nil
}

func (b *TestBackend) GetMetrics() []*Metric {
	b.mu.Lock()
	defer b.mu.Unlock()
	// Return a copy to be safe
	result := make([]*Metric, len(b.metrics))
	copy(result, b.metrics)
	return result
}


func (b *TestBackend) WriteCompressed(data []byte) error {
	return nil
}

func (b *TestBackend) Name() string {
	return "test"
}

func (b *TestBackend) Health() error {
	return nil
}

func (b *TestBackend) Capabilities() BackendCapabilities {
	return BackendCapabilities{
		SupportsHistograms: true,
		SupportsAsyncWrite: false,
	}
}

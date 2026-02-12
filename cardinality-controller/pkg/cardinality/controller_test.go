package cardinality

import (
	"fmt"
	"testing"
	"time"
)

func TestBasicTracking(t *testing.T) {
	config := &Config{
		Policies: PoliciesConfig{
			GlobalLimit:    100,
			PerMetricLimit: 100,
		},
		Controller: ControllerConfig{
			CheckInterval: 1 * time.Second,
			Enabled:       true,
		},
		Mitigation: MitigationConfig{
			AutoMitigation: false,
		},
	}
	
	controller := NewController(config)
	
	// Track some metrics
	labels := map[string]string{
		"service": "api",
		"method":  "GET",
	}
	
	ok := controller.Track("http_requests_total", labels)
	if !ok {
		t.Error("Should allow tracking within threshold")
	}
	
	info, exists := controller.GetMetricInfo("http_requests_total")
	if !exists {
		t.Fatal("Metric should exist")
	}
	
	if info.Cardinality == 0 {
		t.Error("Cardinality should be calculated")
	}
}

func TestHighCardinality(t *testing.T) {
	config := &Config{
		Policies: PoliciesConfig{
			GlobalLimit:    1000,
			PerMetricLimit: 10,
		},
		Controller: ControllerConfig{
			CheckInterval: 1 * time.Second,
			Enabled:       true,
		},
		Mitigation: MitigationConfig{
			AutoMitigation: false,
		},
	}
	
	controller := NewController(config)
	
	// Create high cardinality by adding many unique label values
	for i := 0; i < 20; i++ {
		labels := map[string]string{
			"service": "api",
			"user_id": fmt.Sprintf("user-%d", i),
		}
		controller.Track("requests_by_user", labels)
	}
	
	info, _ := controller.GetMetricInfo("requests_by_user")
	if info.Cardinality <= 10 {
		t.Errorf("Expected high cardinality, got %d", info.Cardinality)
	}
	
	highCard := controller.ListHighCardinalityMetrics(10)
	if len(highCard) == 0 {
		t.Error("Should detect high cardinality metrics")
	}
}

func TestPruning(t *testing.T) {
	config := &Config{
		Policies: PoliciesConfig{
			GlobalLimit:    100,
			PerMetricLimit: 5,
		},
		Controller: ControllerConfig{
			CheckInterval: 1 * time.Second,
			Enabled:       true,
		},
		Mitigation: MitigationConfig{
			AutoMitigation: true,
			LabelRules: []LabelRule{
				{
					Label:  "user_id",
					Action: "drop",
				},
			},
		},
	}
	
	controller := NewController(config)
	
	// Create high cardinality
	for i := 0; i < 10; i++ {
		labels := map[string]string{
			"service": "api",
			"user_id": fmt.Sprintf("user-%d", i),
		}
		// Track returns false if high cardinality detected and mitigated?
		// Logic in Track: if > limit { apply; return false }
		// But first few calls might return true until limit reached.
		controller.Track("requests_by_user", labels)
	}
	
	info, _ := controller.GetMetricInfo("requests_by_user")
	if !info.PruningApplied {
		t.Error("Pruning should have been applied")
	}
	
	if _, exists := info.Labels["user_id"]; exists {
		t.Error("user_id label should have been removed")
	}
}

func TestCostReduction(t *testing.T) {
	config := &Config{
		Policies: PoliciesConfig{
			GlobalLimit:    1000,
			PerMetricLimit: 50,
		},
		Controller: ControllerConfig{
			CheckInterval: 1 * time.Second,
			Enabled:       true,
		},
		Mitigation: MitigationConfig{
			AutoMitigation: true,
			MetricRules: []MetricRule{
				{
					Pattern:    "*",
					Mitigation: "drop", // Not ideal for cost reduction test, maybe aggregate?
					// Implementation only supports drop or continues to label rules
				},
			},
			// To test cost reduction, we want to simulate pruning that reduces cardinality but keeps the metric
			LabelRules: []LabelRule{
				{
					Label:  "user_id",
					Action: "drop",
				},
			},
		},
	}
	
	controller := NewController(config)
	
	// Track metrics with many labels
	for i := 0; i < 100; i++ {
		labels := map[string]string{
			"service":  "api",
			"method":   "GET",
			"user_id":  fmt.Sprintf("user-%d", i),
			"endpoint": "/api/test",
		}
		controller.Track("http_requests", labels)
	}
	
	stats := controller.GetStats()
	if stats.CostReduction == 0 {
		t.Error("Should show cost reduction from pruning")
	}
	
	t.Logf("Cost reduction: %.2f%%", stats.CostReduction)
}

func TestReport(t *testing.T) {
	config := &Config{
		Policies: PoliciesConfig{
			GlobalLimit: 100,
		},
		Controller: ControllerConfig{
			CheckInterval: 1 * time.Second,
			Enabled:       true,
		},
	}
	
	controller := NewController(config)
	
	// Add some metrics
	controller.Track("metric1", map[string]string{"label1": "value1"})
	controller.Track("metric2", map[string]string{"label2": "value2"})
	
	report := controller.GenerateReport()
	if len(report) == 0 {
		t.Error("Report should not be empty")
	}
	
	t.Log(report)
}

func BenchmarkTracking(b *testing.B) {
	config := &Config{
		Policies: PoliciesConfig{
			GlobalLimit: 10000,
		},
		Controller: ControllerConfig{
			CheckInterval: 1 * time.Minute,
			Enabled:       true,
		},
	}
	
	controller := NewController(config)
	labels := map[string]string{
		"service": "api",
		"method":  "GET",
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		controller.Track("http_requests_total", labels)
	}
}
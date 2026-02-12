package mlobservability

import (
	"testing"
	"time"
)

func TestNewMLMonitor(t *testing.T) {
	config := Config{
		EnableDriftDetection: true,
		EnableDataQualityMonitor: true,
	}
	
	monitor := NewMLMonitor(config)
	
	if monitor == nil {
		t.Fatal("monitor is nil")
	}
}

func TestRegisterModel(t *testing.T) {
	config := Config{
		EnableDriftDetection: true,
	}
	
	monitor := NewMLMonitor(config)
	
	modelMonitor := monitor.RegisterModel("test-model", "1.0")
	
	if modelMonitor == nil {
		t.Fatal("model monitor is nil")
	}
	
	if modelMonitor.Name != "test-model" {
		t.Errorf("expected model name 'test-model', got %s", modelMonitor.Name)
	}
}

func TestRecordInference(t *testing.T) {
	monitor := NewMLMonitor(Config{})
	
	monitor.RegisterModel("test-model", "1.0")
	
	data := InferenceData{
		ID:       "inf_1",
		Timestamp: time.Now(),
		Features: map[string]float64{
			"feature1": 1.5,
			"feature2": 2.5,
		},
		Prediction: "class_a",
		Confidence: 0.95,
		Latency:    100 * time.Millisecond,
	}
	
	err := monitor.RecordInference("test-model", data)
	if err != nil {
		t.Fatalf("failed to record inference: %v", err)
	}
	
	stats := monitor.GetModelStats("test-model")
	
	inferences, ok := stats["inferences"].(int64)
	if !ok {
		t.Fatalf("inferences stats is not int64: %T", stats["inferences"])
	}
	if inferences != 1 {
		t.Errorf("expected 1 inference, got %v", inferences)
	}
}

func TestDriftDetection(t *testing.T) {
	monitor := NewMLMonitor(Config{
		EnableDriftDetection: true,
		DriftThreshold:       0.1,
	})
	
	monitor.RegisterModel("test-model", "1.0")
	
	baseline := &DistributionStats{
		Mean: 50.0,
		Std:  10.0,
		Min:  30.0,
		Max:  70.0,
	}
	
	monitor.SetBaseline("test-model", baseline)
	
	current := &DistributionStats{
		Mean: 55.0,
		Std:  10.5,
		Min:  32.0,
		Max:  75.0,
	}
	
	score, drifted, err := monitor.DetectDrift("test-model", current)
	
	if err != nil {
		t.Fatalf("failed to detect drift: %v", err)
	}
	
	if score < 0 {
		t.Errorf("expected positive drift score, got %f", score)
	}
	
	_ = drifted
}

func TestDataQuality(t *testing.T) {
	monitor := NewMLMonitor(Config{
		EnableDataQualityMonitor: true,
		DataQualityThreshold:     0.8,
	})
	
	monitor.RegisterModel("test-model", "1.0")
	
	data := InferenceData{
		ID:        "inf_1",
		Timestamp: time.Now(),
		Features: map[string]float64{
			"feature1": 1.5,
		},
		Prediction: "class_a",
		Latency:    100 * time.Millisecond,
	}
	
	monitor.RecordInference("test-model", data)
	
	modelMonitor := monitor.GetModelMonitor("test-model")
	if modelMonitor == nil {
		t.Fatal("model monitor is nil")
	}
	
	if modelMonitor.DataQualityScore < 0 || modelMonitor.DataQualityScore > 1 {
		t.Errorf("invalid data quality score: %f", modelMonitor.DataQualityScore)
	}
}

func TestFeatureDrift(t *testing.T) {
	monitor := NewMLMonitor(Config{
		EnableDriftDetection: true,
	})
	
	monitor.RegisterModel("test-model", "1.0")
	
	// Record multiple inferences
	for i := 0; i < 10; i++ {
		data := InferenceData{
			ID:        "inf_" + string(rune(i)),
			Timestamp: time.Now(),
			Features: map[string]float64{
				"feature1": 1.5 + float64(i)*0.1,
				"feature2": 2.5 + float64(i)*0.2,
			},
			Prediction: "class_a",
			Latency:    100 * time.Millisecond,
		}
		
		monitor.RecordInference("test-model", data)
	}
	
	featureDrift := monitor.DetectFeatureDrift("test-model")
	
	if len(featureDrift) == 0 {
		t.Fatal("expected feature drift results")
	}
}

func TestAlerts(t *testing.T) {
	monitor := NewMLMonitor(Config{
		EnableDataQualityMonitor: true,
		AlertOnDataQuality:       true,
	})
	
	monitor.RegisterModel("test-model", "1.0")
	
	alerts := monitor.GetAllAlerts()
	initialCount := len(alerts)
	
	// Simulate low quality data
	data := InferenceData{
		ID:        "inf_1",
		Timestamp: time.Now(),
		Features:  map[string]float64{}, // Empty features = poor quality
		Prediction: "class_a",
		Latency:    100 * time.Millisecond,
	}
	
	monitor.RecordInference("test-model", data)
	
	alerts = monitor.GetAllAlerts()
	if len(alerts) <= initialCount {
		t.Fatal("expected new alert for poor data quality")
	}
}
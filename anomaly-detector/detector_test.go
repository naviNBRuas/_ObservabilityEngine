package anomalydetector

import (
	"testing"
	"time"
)

func TestNewAnomalyDetector(t *testing.T) {
	config := &Config{
		Sensitivity:        SensitivityMedium,
		WindowSize:          100,
		AdaptiveThresholds:  true,
	}
	
	detector := NewAnomalyDetector(config)
	
	if detector == nil {
		t.Fatal("detector is nil")
	}
    if detector.anomalyStats == nil {
        t.Fatal("anomalyStats should be initialized")
    }
}

func TestRecordMetric(t *testing.T) {
	detector := NewAnomalyDetector(&Config{
		Sensitivity: SensitivityMedium,
	})
	
	dataPoint := &DataPoint{
		Timestamp: time.Now(),
		Value:     42.5,
		Labels:    map[string]string{"host": "server1"},
	}
	
	// First point shouldn't trigger anomaly
	anomaly := detector.RecordMetric("cpu_usage", dataPoint)
	
	if anomaly != nil {
		t.Log("Anomaly detected on first point")
	}
    
    // Check stats
    if detector.anomalyStats.TotalDetections != 1 {
        t.Errorf("Expected 1 total detection check, got %d", detector.anomalyStats.TotalDetections)
    }
}

func TestDetectAnomalies(t *testing.T) {
	detector := NewAnomalyDetector(&Config{
		Sensitivity: SensitivityMedium,
	})
	
	// Train with normal data points
    var dataPoints []DataPoint
	for i := 0; i < 50; i++ {
		dp := DataPoint{
			Timestamp: time.Now().Add(time.Duration(i) * time.Second),
			Value:     float64(i%10 + 45), // Values between 45 and 54
			Labels:    map[string]string{"host": "server1"},
		}
        dataPoints = append(dataPoints, dp)
	}
    
    detector.Train("cpu_usage", dataPoints)
	
	// Record anomaly
	anomalyPoint := &DataPoint{
		Timestamp: time.Now().Add(51 * time.Second),
		Value:     150.0, // Major anomaly
		Labels:    map[string]string{"host": "server1"},
	}
	
	result := detector.RecordMetric("cpu_usage", anomalyPoint)
	
	if result == nil {
        t.Fatal("Expected anomaly, got nil")
	}
    
    if result.Value != 150.0 {
        t.Errorf("Expected value 150.0, got %f", result.Value)
    }
    
    if detector.anomalyStats.TruePositives != 1 {
         t.Errorf("Expected 1 true positive, got %d", detector.anomalyStats.TruePositives)
    }
}

func TestSeasonalityDetection(t *testing.T) {
    detector := NewAnomalyDetector(&Config{})
    
    // Create data with clear hourly pattern: Hour X = Value X
    var dataPoints []DataPoint
    // Use fixed UTC time to avoid local timezone truncation issues
    now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
    
    for day := 0; day < 3; day++ {
        for hour := 0; hour < 24; hour++ {
            ts := now.Add(time.Duration(day) * 24 * time.Hour).Add(time.Duration(hour) * time.Hour)
            dp := DataPoint{
                Timestamp: ts,
                Value:     float64(hour), // Value equals hour of day (0-23)
            }
            dataPoints = append(dataPoints, dp)
        }
    }
    
    detector.Train("seasonal_metric", dataPoints)
    baseline := detector.GetBaseline("seasonal_metric")
    
    if baseline.Seasonality == nil {
        t.Fatal("Seasonality should be detected")
    }
    
    // Check Hour 10
    expected := 10.0
    actual := baseline.Seasonality.DailyPattern[10]
    if actual != expected {
        t.Errorf("Expected hourly pattern at 10 to be %f, got %f", expected, actual)
    }
}

func TestMultipleDetectors(t *testing.T) {
    // Tests that default detectors are registered
	detector := NewAnomalyDetector(&Config{
		Sensitivity: SensitivityMedium,
	})
    
    if len(detector.detectors) < 3 {
        t.Errorf("Expected at least 3 detectors, got %d", len(detector.detectors))
    }
}

func TestGetMetricStats(t *testing.T) {
	detector := NewAnomalyDetector(&Config{
		Sensitivity: SensitivityMedium,
	})
	
	for i := 0; i < 50; i++ {
		dataPoint := &DataPoint{
			Timestamp: time.Now().Add(time.Duration(i) * time.Second),
			Value:     float64(i%10 + 45),
			Labels:    map[string]string{"host": "server1"},
		}
		detector.RecordMetric("cpu_usage", dataPoint)
	}
	
	stats := detector.GetMetricStats("cpu_usage")
	
	if stats == nil {
		t.Fatal("stats is nil")
	}
    
    if stats["count"] != 50 {
        t.Errorf("Expected count 50, got %f", stats["count"])
    }
}


func BenchmarkRecordMetric(b *testing.B) {
	detector := NewAnomalyDetector(&Config{
		Sensitivity: SensitivityMedium,
	})
	
	dataPoint := &DataPoint{
		Timestamp: time.Now(),
		Value:     42.5,
		Labels:    map[string]string{"host": "server1"},
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		detector.RecordMetric("cpu_usage", dataPoint)
	}
}

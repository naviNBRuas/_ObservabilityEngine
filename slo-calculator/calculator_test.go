package slocalculator

import (
	"testing"
	"time"
)

func TestAvailabilitySLO(t *testing.T) {
	calc := NewCalculator()
	name := "api-uptime"
	
	// Define 99% availability target over 1 hour
	calc.DefineSLO(SLOConfig{
		Name:   name,
		Type:   AvailabilitySLO,
		Target: 99.0,
		Window: time.Hour,
	})

	// Record 99 successes and 1 failure
	for i := 0; i < 99; i++ {
		calc.RecordSLI(name, &SLI{
			Timestamp: time.Now(),
			Success:   true,
		})
	}
	calc.RecordSLI(name, &SLI{
		Timestamp: time.Now(),
		Success:   false,
	})

	slo, err := calc.GetSLO(name)
	if err != nil {
		t.Fatalf("Failed to get SLO: %v", err)
	}

	// 99 successes, 1 failure = 99% availability
	// Target is 99%, so we are exactly on target.
	// Error Budget = 1%. Error Rate = 1%. Burn Rate = 1.0.
	
	epsilon := 0.000001
	if calcDiff(slo.BurnRate, 1.0) > epsilon {
		t.Errorf("Expected BurnRate 1.0, got %f", slo.BurnRate)
	}
	
	if calcDiff(slo.BudgetRemaining, 0.0) > epsilon {
		t.Errorf("Expected BudgetRemaining 0.0, got %f", slo.BudgetRemaining)
	}
}

func calcDiff(a, b float64) float64 {
	if a < b {
		return b - a
	}
	return a - b
}

func TestLatencySLO(t *testing.T) {
	calc := NewCalculator()
	name := "api-latency"
	
	// Define 90% requests under 100ms
	calc.DefineSLO(SLOConfig{
		Name:             name,
		Type:             LatencySLO,
		Target:           90.0,
		Window:           time.Hour,
		LatencyThreshold: 100 * time.Millisecond,
	})

	// 9 fast requests, 1 slow request
	for i := 0; i < 9; i++ {
		calc.RecordSLI(name, &SLI{
			Timestamp: time.Now(),
			Latency:   50 * time.Millisecond,
		})
	}
	calc.RecordSLI(name, &SLI{
		Timestamp: time.Now(),
		Latency:   200 * time.Millisecond,
	})

	slo, _ := calc.GetSLO(name)
	
	// 90% success rate. 
	// Target 90%.
	// Should be BurnRate 1.0
	
	epsilon := 0.000001
	if calcDiff(slo.BurnRate, 1.0) > epsilon {
		t.Errorf("Expected BurnRate 1.0, got %f", slo.BurnRate)
	}
}

func TestWindowTrimming(t *testing.T) {
	calc := NewCalculator()
	name := "test-window"
	window := 100 * time.Millisecond
	
	calc.DefineSLO(SLOConfig{
		Name:   name,
		Type:   AvailabilitySLO,
		Target: 99.9,
		Window: window,
	})

	// Add old record
	calc.RecordSLI(name, &SLI{
		Timestamp: time.Now().Add(-200 * time.Millisecond),
		Success:   true,
	})

	// Add new record
	calc.RecordSLI(name, &SLI{
		Timestamp: time.Now(),
		Success:   true,
	})

	// Access internal map for testing
	// In real test, we might export a helper or check Count via public API if available.
	// We'll rely on the logic that CalculateSLO uses the slice.
	// Wait, I can check if the metrics reflect only 1 item?
	// If both were there, 2 items.
	
	// Since both are successes, it doesn't change the percentage (100%).
	// But let's check internal state via reflection or just trust the logic?
	// Better: use GetSLO and see if we can deduce count? No count in SLO struct.
	// I'll add a simple test helper or inspect internal via package access (since test is in same package)
	
	c := calc // same package
	c.mu.RLock()
	count := len(c.slis[name])
	c.mu.RUnlock()
	
	if count != 1 {
		t.Errorf("Expected 1 SLI after trimming, got %d", count)
	}
}

func TestBurnRateAlert(t *testing.T) {
	calc := NewCalculator()
	name := "burn-test"
	
	// Target 99.9% (0.1% error budget)
	calc.DefineSLO(SLOConfig{
		Name:   name,
		Type:   AvailabilitySLO,
		Target: 99.9,
		Window: time.Hour,
	})

	// We want to trigger a high burn rate.
	// If we have 100 requests, and 10 fail.
	// Error rate = 10%.
	// Budget = 0.1%.
	// Burn Rate = 10 / 0.1 = 100x.
	
	for i := 0; i < 90; i++ {
		calc.RecordSLI(name, &SLI{Timestamp: time.Now(), Success: true})
	}
	for i := 0; i < 10; i++ {
		calc.RecordSLI(name, &SLI{Timestamp: time.Now(), Success: false})
	}

	alert, msg := calc.GetBurnRateAlert(name)
	if !alert {
		t.Error("Expected burn rate alert")
	}
	t.Logf("Alert message: %s", msg)
}

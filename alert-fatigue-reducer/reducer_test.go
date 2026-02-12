package reducer

import (
	"testing"
	"time"
)

func TestNewAlertFatigueReducer(t *testing.T) {
	config := Config{}
	config.Deduplication.Window = 5 * time.Minute
	config.Correlation.MaxGroupSize = 10
	config.Correlation.Window = 10 * time.Minute
	
	reducer := NewAlertFatigueReducer(config)
	
	if reducer == nil {
		t.Fatal("reducer is nil")
	}
}

func TestProcessAlert(t *testing.T) {
	config := Config{}
	config.Deduplication.Window = 5 * time.Minute
	config.Deduplication.Enabled = true
	reducer := NewAlertFatigueReducer(config)
	
	alert := &Alert{
		Name:      "High CPU",
		Source:    "prometheus",
		Severity:  "critical",
		Timestamp: time.Now(),
		Labels:    map[string]string{"host": "server1"},
	}
	
	result := reducer.ProcessAlert(alert)
	
	if result == nil {
		t.Fatal("result is nil")
	}
}

func TestDeduplication(t *testing.T) {
	config := Config{}
	config.Deduplication.Window = 5 * time.Minute
	config.Deduplication.Enabled = true
	reducer := NewAlertFatigueReducer(config)
	
	alert := &Alert{
		Name:      "High CPU",
		Source:    "prometheus",
		Severity:  "critical",
		Timestamp: time.Now(),
		Labels:    map[string]string{"host": "server1"},
	}
	
	result1 := reducer.ProcessAlert(alert)
	result2 := reducer.ProcessAlert(alert)
	
	if result1 == nil || result2 == nil {
		t.Fatal("results are nil")
	}
	
	if !result1.IsDuplicate && result2.IsDuplicate {
		// Second alert should be marked as duplicate
	} else if result2.IsDuplicate == false {
		t.Fatal("Second alert was NOT marked as duplicate")
	}
}

func TestGrouping(t *testing.T) {
	config := Config{}
	config.Correlation.MaxGroupSize = 5
	reducer := NewAlertFatigueReducer(config)
	
	for i := 0; i < 10; i++ {
		alert := &Alert{
			Name:      "High CPU",
			Source:    "prometheus",
			Severity:  "warning",
			Timestamp: time.Now(),
			Labels:    map[string]string{"host": "server1", "instance": string(rune(i))},
		}
		reducer.ProcessAlert(alert)
	}
	
	stats := reducer.GetStats()
	
	if stats == nil {
		t.Fatal("stats is nil")
	}
}

func TestGetStats(t *testing.T) {
	reducer := NewAlertFatigueReducer(Config{})
	
	alert := &Alert{
		Name:      "High CPU",
		Source:    "prometheus",
		Severity:  "critical",
		Timestamp: time.Now(),
		Labels:    map[string]string{},
	}
	
	reducer.ProcessAlert(alert)
	reducer.ProcessAlert(alert)
	
	stats := reducer.GetStats()
	
	if stats == nil {
		t.Fatal("stats is nil")
	}
	
	if stats["total_alerts"] != 2 {
		t.Errorf("expected 2 total alerts, got %v", stats["total_alerts"])
	}
}

func TestSilenceAlert(t *testing.T) {
	reducer := NewAlertFatigueReducer(Config{})
	
	err := reducer.SilenceAlert("High CPU", 1*time.Hour)
	if err != nil {
		t.Fatalf("failed to silence: %v", err)
	}
}

func TestCorrelation(t *testing.T) {
	config := Config{}
	config.Correlation.Window = 10 * time.Minute
	reducer := NewAlertFatigueReducer(config)
	
	alert1 := &Alert{
		Name:      "High CPU",
		Source:    "prometheus",
		Severity:  "critical",
		Timestamp: time.Now(),
		Labels:    map[string]string{"host": "server1"},
	}
	
	alert2 := &Alert{
		Name:      "High Memory",
		Source:    "prometheus",
		Severity:  "critical",
		Timestamp: time.Now(),
		Labels:    map[string]string{"host": "server1"},
	}
	
	reducer.ProcessAlert(alert1)
	reducer.ProcessAlert(alert2)
	
	groups := reducer.GetAlertGroups()
	
	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}
}

func BenchmarkProcessAlert(b *testing.B) {
	config := Config{}
	config.Deduplication.Window = 5 * time.Minute
	reducer := NewAlertFatigueReducer(config)
	
	alert := &Alert{
		Name:      "High CPU",
		Source:    "prometheus",
		Severity:  "critical",
		Timestamp: time.Now(),
		Labels:    map[string]string{"host": "server1"},
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reducer.ProcessAlert(alert)
	}
}

func TestLoadConfig(t *testing.T) {
	_, err := LoadConfig("config.yaml")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
}

func TestRouting(t *testing.T) {
	config := Config{
		Routing: RoutingConfig{
			DefaultDestination: "slack-general",
			Rules: []RoutingRule{
				{
					Name:        "critical-payments",
					Match:       map[string]interface{}{"severity": "critical", "service": "payments"},
					Destination: "pagerduty-payments",
				},
				{
					Name:        "db-issues",
					Match:       map[string]interface{}{"service": "database"},
					Destination: "slack-db-ops",
				},
			},
		},
	}
	
	reducer := NewAlertFatigueReducer(config)
	
	// Test Case 1: Match first rule
	alert1 := &Alert{
		Name:     "PaymentFailed",
		Severity: "critical",
		Labels:   map[string]string{"service": "payments"},
	}
	if dest := reducer.RouteAlert(alert1); dest != "pagerduty-payments" {
		t.Errorf("expected pagerduty-payments, got %s", dest)
	}
	
	// Test Case 2: Match second rule
	alert2 := &Alert{
		Name:     "DBConnectionRefused",
		Severity: "warning",
		Labels:   map[string]string{"service": "database"},
	}
	if dest := reducer.RouteAlert(alert2); dest != "slack-db-ops" {
		t.Errorf("expected slack-db-ops, got %s", dest)
	}
	
	// Test Case 3: Default destination
	alert3 := &Alert{
		Name:     "LowDiskSpace",
		Severity: "warning",
		Labels:   map[string]string{"service": "frontend"},
	}
	if dest := reducer.RouteAlert(alert3); dest != "slack-general" {
		t.Errorf("expected slack-general, got %s", dest)
	}
}

func TestPriority(t *testing.T) {
	config := Config{
		Priority: PriorityConfig{
			Enabled: true,
			Factors: PriorityFactors{
				SeverityWeight:       1.0,
				BusinessImpactWeight: 1.0,
			},
			SeverityScores: map[string]int{
				"critical": 10,
				"warning":  5,
			},
			BusinessImpact: map[string]int{
				"payments": 10,
			},
		},
	}
	
	reducer := NewAlertFatigueReducer(config)
	
	// Test Case 1: High Priority (Critical + Payments)
	// Score = 10 * 1.0 + 10 * 1.0 = 20
	alert1 := &Alert{
		Name:     "PaymentFailed",
		Severity: "critical",
		Labels:   map[string]string{"service": "payments"},
	}
	processed1 := reducer.ProcessAlert(alert1)
	if processed1.Priority != 20 {
		t.Errorf("expected priority 20, got %d", processed1.Priority)
	}
	
	// Test Case 2: Medium Priority (Warning + Payments)
	// Score = 5 * 1.0 + 10 * 1.0 = 15
	alert2 := &Alert{
		Name:     "PaymentSlow",
		Severity: "warning",
		Labels:   map[string]string{"service": "payments"},
	}
	processed2 := reducer.ProcessAlert(alert2)
	if processed2.Priority != 15 {
		t.Errorf("expected priority 15, got %d", processed2.Priority)
	}
	
	// Test Case 3: Low Priority (Warning + Unknown Service)
	// Score = 5 * 1.0 + 0 = 5
	alert3 := &Alert{
		Name:     "DiskFull",
		Severity: "warning",
		Labels:   map[string]string{"service": "logging"},
	}
	processed3 := reducer.ProcessAlert(alert3)
	if processed3.Priority != 5 {
		t.Errorf("expected priority 5, got %d", processed3.Priority)
	}
}
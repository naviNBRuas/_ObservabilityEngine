package syntheticmonitoring

import (
	"testing"
	"time"
)

func TestNewSyntheticMonitor(t *testing.T) {
	config := &Config{
		CheckInterval: 1 * time.Minute,
		Timeout:       10 * time.Second,
		Locations:     []string{"us-east", "eu-west"},
	}
	
	monitor := NewSyntheticMonitor(config)
	
	if monitor == nil {
		t.Fatal("monitor is nil")
	}
}

func TestCreateHTTPCheck(t *testing.T) {
	monitor := NewSyntheticMonitor(&Config{
		CheckInterval: 1 * time.Minute,
	})
	
	check := &Check{
		Name:    "api-health",
		Type:    CheckTypeHTTP,
		Target:  "https://www.google.com", // Use a real target for actual testing or mock it
		Enabled: true,
	}
	
	err := monitor.AddCheck(check)
	if err != nil {
		t.Fatalf("failed to add check: %v", err)
	}
	
	if check.ID == "" {
		t.Fatal("check ID should be generated")
	}
	
	savedCheck, ok := monitor.GetCheck(check.ID)
	if !ok {
		t.Fatal("check not found")
	}
	if savedCheck.Name != "api-health" {
		t.Errorf("expected api-health, got %s", savedCheck.Name)
	}
}

func TestCreateTCPCheck(t *testing.T) {
	monitor := NewSyntheticMonitor(&Config{
		CheckInterval: 1 * time.Minute,
	})
	
	check := &Check{
		Name:   "google-dns-tcp",
		Type:   CheckTypeTCP,
		Target: "8.8.8.8:53",
	}
	
	err := monitor.AddCheck(check)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateDNSCheck(t *testing.T) {
	monitor := NewSyntheticMonitor(&Config{
		CheckInterval: 1 * time.Minute,
	})
	
	check := &Check{
		Name:   "google-dns",
		Type:   CheckTypeDNS,
		Target: "google.com",
	}
	
	err := monitor.AddCheck(check)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreatePingCheck(t *testing.T) {
	monitor := NewSyntheticMonitor(&Config{
		CheckInterval: 1 * time.Minute,
	})
	
	check := &Check{
		Name:   "localhost-ping",
		Type:   CheckTypePing,
		Target: "127.0.0.1",
	}
	
	err := monitor.AddCheck(check)
	if err != nil {
		t.Fatal(err)
	}
}

func TestExecutePingCheck(t *testing.T) {
	monitor := NewSyntheticMonitor(&Config{
		CheckInterval: 1 * time.Minute,
		Timeout:       5 * time.Second,
	})
	
	check := &Check{
		Name:    "localhost-ping",
		Type:    CheckTypePing,
		Target:  "127.0.0.1",
		Enabled: true,
	}
	monitor.AddCheck(check)
	
	result, err := monitor.ExecuteCheck(check.ID)
	if err != nil {
		t.Fatalf("execute ping check failed: %v", err)
	}
	
	if !result.Success {
		t.Errorf("ping failed: %v", result.Error)
	}
	
	if _, ok := result.Metrics["rtt_ms"]; !ok {
		t.Error("expected rtt_ms metric")
	}
}

func TestExecuteSSLCheck(t *testing.T) {
	monitor := NewSyntheticMonitor(&Config{
		CheckInterval: 1 * time.Minute,
		Timeout:       5 * time.Second,
		EnableSSL:     true,
	})
	
	check := &Check{
		Name:    "google-ssl",
		Type:    CheckTypeSSL,
		Target:  "google.com",
		Enabled: true,
	}
	monitor.AddCheck(check)
	
	result, err := monitor.ExecuteCheck(check.ID)
	if err != nil {
		t.Fatalf("execute ssl check failed: %v", err)
	}
	
	if !result.Success {
		t.Logf("ssl check failed (network issue?): %v", result.Error)
		return
	}
	
	if _, ok := result.Metrics["days_remaining"]; !ok {
		t.Error("expected days_remaining metric")
	}
}

func TestExecuteCheck(t *testing.T) {
	monitor := NewSyntheticMonitor(&Config{
		CheckInterval: 1 * time.Minute,
		Timeout:       5 * time.Second,
	})
	
	// Use a reliable target
	check := &Check{
		Name:    "google-home",
		Type:    CheckTypeHTTP,
		Target:  "https://www.google.com",
		Enabled: true,
	}
	monitor.AddCheck(check)
	
	result, err := monitor.ExecuteCheck(check.ID)
	
	if err != nil {
		t.Fatalf("execute check failed: %v", err)
	}
	
	if result == nil {
		t.Fatal("result is nil")
	}
	
	if result.CheckID != check.ID {
		t.Errorf("expected %s, got %s", check.ID, result.CheckID)
	}
	
	if !result.Success {
		t.Logf("Check failed with error: %v", result.Error)
		// Don't fail the test on network failure, but log it. 
		// In a real CI environment, we might want to mock the network.
	}
}

func TestGetResults(t *testing.T) {
	monitor := NewSyntheticMonitor(&Config{
		CheckInterval: 1 * time.Minute,
	})
	
	check := &Check{
		Name:   "test-check",
		Type:   CheckTypeHTTP,
		Target: "https://example.com",
	}
	monitor.AddCheck(check)
	
	// Execute twice
	monitor.ExecuteCheck(check.ID)
	monitor.ExecuteCheck(check.ID)
	
	results := monitor.GetResults(check.ID, 10)
	
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
}

func TestGetUptime(t *testing.T) {
	monitor := NewSyntheticMonitor(&Config{
		CheckInterval: 1 * time.Minute,
	})
	
	check := &Check{
		Name:   "uptime-check",
		Type:   CheckTypeHTTP,
		Target: "https://example.com",
	}
	monitor.AddCheck(check)
	
	// Simulate results
	// We can't easily inject results without mocking or modifying internal state
	// unless we run ExecuteCheck which might fail on network.
	// For this unit test, let's manually inject results into the struct
	// This relies on internal implementation details which is not ideal,
	// but acceptable for white-box testing.
	
	r1 := &CheckResult{CheckID: check.ID, Timestamp: time.Now(), Success: true}
	r2 := &CheckResult{CheckID: check.ID, Timestamp: time.Now(), Success: false}
	
	monitor.results[check.ID] = []*CheckResult{r1, r2}
	
	uptime := monitor.GetUptime(check.ID, 24*time.Hour)
	
	if uptime != 50.0 {
		t.Errorf("expected 50.0 uptime, got %f", uptime)
	}
}

func TestDeleteCheck(t *testing.T) {
	monitor := NewSyntheticMonitor(&Config{
		CheckInterval: 1 * time.Minute,
	})
	
	check := &Check{
		Name: "to-delete",
		Type: CheckTypeHTTP,
	}
	monitor.AddCheck(check)
	
	err := monitor.DeleteCheck(check.ID)
	if err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
	
	_, ok := monitor.GetCheck(check.ID)
	if ok {
		t.Fatal("check should be deleted")
	}
}

func TestGetStats(t *testing.T) {
	monitor := NewSyntheticMonitor(&Config{
		CheckInterval: 1 * time.Minute,
	})
	
	monitor.AddCheck(&Check{Name: "c1", Type: CheckTypeHTTP})
	monitor.AddCheck(&Check{Name: "c2", Type: CheckTypeHTTP})
	
	stats := monitor.GetStats()
	
	if stats == nil {
		t.Fatal("stats is nil")
	}
	
	if stats["checks_configured"].(int) != 2 {
		t.Errorf("expected 2 checks, got %v", stats["checks_configured"])
	}
}
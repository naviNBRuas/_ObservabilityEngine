package infra

import (
	"testing"
)

func TestNewInfrastructureMonitor(t *testing.T) {
	config := Config{
		EnableHostMonitoring: true,
	}
	
	monitor, err := NewInfrastructureMonitor(config)
	if err != nil {
		t.Fatalf("failed to create monitor: %v", err)
	}
	
	defer monitor.Shutdown()
	
	if monitor == nil {
		t.Fatal("monitor is nil")
	}
}

func TestKubernetesConfiguration(t *testing.T) {
	config := Config{
		EnableKubernetesMonitoring: true,
		KubeConfig:               "/tmp/nonexistent-config",
	}
	
	monitor, err := NewInfrastructureMonitor(config)
	if err != nil {
		t.Fatalf("failed to create monitor with k8s config: %v", err)
	}
	defer monitor.Shutdown()
	
	// Should be safe to call even if client init failed (it would just return early)
	monitor.collectKubernetesMetrics()
}

func TestCollectProcessMetrics(t *testing.T) {
	config := Config{
		TrackProcesses: true,
	}
	
	monitor, _ := NewInfrastructureMonitor(config)
	defer monitor.Shutdown()
	
	monitor.collectProcessMetrics()
	
	// We might not have permissions or there might be errors, but we should verify
	// the map was initialized at least.
	
	monitor.mu.RLock()
	procCount := len(monitor.processes)
	monitor.mu.RUnlock()
	
	// It's possible to have 0 processes visible depending on env, but code should run.
	t.Logf("Collected %d processes", procCount)
}

func TestCollectHostMetrics(t *testing.T) {
	config := Config{
		EnableHostMonitoring: true,
	}
	
	monitor, _ := NewInfrastructureMonitor(config)
	defer monitor.Shutdown()
	
	monitor.collectHostMetrics()
	
	hosts := monitor.ListHosts()
	
	if len(hosts) == 0 {
		t.Fatal("no hosts collected")
	}
	
	host := hosts[0]
	
	if host.Hostname == "" {
		t.Fatal("hostname is empty")
	}
}

func TestGetHostMetrics(t *testing.T) {
	config := Config{
		EnableHostMonitoring: true,
	}
	
	monitor, _ := NewInfrastructureMonitor(config)
	defer monitor.Shutdown()
	
	monitor.collectHostMetrics()
	
	hosts := monitor.ListHosts()
	if len(hosts) == 0 {
		t.Fatal("no hosts")
	}
	
	hostname := hosts[0].Hostname
	metrics := monitor.GetHostMetrics(hostname)
	
	if metrics == nil {
		t.Fatal("metrics is nil")
	}
	
	if metrics.Hostname != hostname {
		t.Errorf("expected %s, got %s", hostname, metrics.Hostname)
	}
}

func TestResourceInventory(t *testing.T) {
	config := Config{
		EnableHostMonitoring: true,
	}
	
	monitor, _ := NewInfrastructureMonitor(config)
	defer monitor.Shutdown()
	
	monitor.collectHostMetrics()
	
	inventory := monitor.GetResourceInventory()
	
	if inventory == nil {
		t.Fatal("inventory is nil")
	}
	
	if inventory["hosts"] == 0 {
		t.Fatal("no hosts in inventory")
	}
}

func TestHealthCheck(t *testing.T) {
	config := Config{
		EnableHostMonitoring: true,
	}
	
	monitor, _ := NewInfrastructureMonitor(config)
	defer monitor.Shutdown()
	
	monitor.collectHostMetrics()
	
	health := monitor.HealthCheck()
	
	if health == nil {
		t.Fatal("health is nil")
	}
}

func TestAutoscalingRecommender(t *testing.T) {
	config := Config{
		EnableContainerMonitoring: true,
	}
	
	monitor, _ := NewInfrastructureMonitor(config)
	defer monitor.Shutdown()
	
	recommender := NewAutoscalingRecommender(monitor)
	
	recommendations := recommender.GetRecommendations()
	
	if recommendations == nil {
		t.Fatal("recommendations is nil")
	}
}

func TestShutdown(t *testing.T) {
	config := Config{
		EnableHostMonitoring: true,
	}
	
	monitor, _ := NewInfrastructureMonitor(config)
	
	err := monitor.Shutdown()
	if err != nil {
		t.Fatalf("failed to shutdown: %v", err)
	}
}

func BenchmarkCollectHostMetrics(b *testing.B) {
	config := Config{
		EnableHostMonitoring: true,
	}
	
	monitor, _ := NewInfrastructureMonitor(config)
	defer monitor.Shutdown()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		monitor.collectHostMetrics()
	}
}

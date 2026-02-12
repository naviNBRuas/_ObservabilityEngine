package retention

import (
	"testing"
)

func TestNewRetentionManager(t *testing.T) {
	config := Config{
		HotRetentionDays:      7,
		WarmRetentionDays:     30,
		ColdRetentionDays:     90,
		EnableAutoTiering:     true,
	}
	
	manager, err := NewRetentionManager(config)
	if err != nil {
		t.Fatalf("failed to create manager: %v", err)
	}
	
	if manager == nil {
		t.Fatal("manager is nil")
	}
}

func TestStoreData(t *testing.T) {
	config := Config{
		HotRetentionDays: 7,
	}
	
	manager, _ := NewRetentionManager(config)
	defer manager.Shutdown()
	
	data, err := manager.StoreData("metrics", "host1", map[string]interface{}{"value": 42})
	
	if err != nil {
		t.Fatalf("failed to store data: %v", err)
	}
	
	if data == nil {
		t.Fatal("data is nil")
	}
	
	if data.DataType != "metrics" {
		t.Errorf("expected metrics, got %s", data.DataType)
	}
}

func TestTierData(t *testing.T) {
	config := Config{
		HotRetentionDays: 7,
	}
	
	manager, _ := NewRetentionManager(config)
	defer manager.Shutdown()
	
	data, _ := manager.StoreData("metrics", "host1", map[string]interface{}{})
	
	err := manager.TierData(data.ID, "warm")
	if err != nil {
		t.Fatalf("failed to tier data: %v", err)
	}
}

func TestRetentionPolicy(t *testing.T) {
	config := Config{
		HotRetentionDays: 7,
	}
	
	manager, _ := NewRetentionManager(config)
	defer manager.Shutdown()
	
	policy := manager.GetRetentionPolicy("metrics")
	
	if policy == nil {
		t.Fatal("policy is nil")
	}
	
	if policy.Name != "default-metrics" {
		t.Errorf("expected default-metrics, got %s", policy.Name)
	}
}

func TestUpdatePolicy(t *testing.T) {
	config := Config{
		HotRetentionDays: 7,
	}
	
	manager, _ := NewRetentionManager(config)
	defer manager.Shutdown()
	
	policy := manager.GetRetentionPolicy("metrics")
	policy.HotDays = 14
	
	err := manager.UpdatePolicy(policy)
	if err != nil {
		t.Fatalf("failed to update policy: %v", err)
	}
}

func TestTieringStats(t *testing.T) {
	config := Config{
		HotRetentionDays: 7,
	}
	
	manager, _ := NewRetentionManager(config)
	defer manager.Shutdown()
	
	// Store some data
	manager.StoreData("metrics", "host1", map[string]interface{}{})
	manager.StoreData("logs", "host1", map[string]interface{}{})
	
	stats := manager.GetTieringStats()
	
	if stats == nil {
		t.Fatal("stats is nil")
	}
	
	if stats["total_data_points"] != 2 {
		t.Errorf("expected 2 data points, got %v", stats["total_data_points"])
	}
}

func TestStorageTiers(t *testing.T) {
	config := Config{
		HotRetentionDays: 7,
	}
	
	manager, _ := NewRetentionManager(config)
	defer manager.Shutdown()
	
	data, _ := manager.StoreData("metrics", "host1", map[string]interface{}{})
	
	if data.CurrentTier != "hot" {
		t.Errorf("expected hot tier, got %s", data.CurrentTier)
	}
}

func BenchmarkStoreData(b *testing.B) {
	config := Config{
		HotRetentionDays: 7,
	}
	
	manager, _ := NewRetentionManager(config)
	defer manager.Shutdown()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		manager.StoreData("metrics", "host1", map[string]interface{}{"value": i})
	}
}

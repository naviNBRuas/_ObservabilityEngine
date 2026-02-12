package retention

import (
	"os"
	"testing"
)

func TestGetData(t *testing.T) {
	config := Config{HotRetentionDays: 7}
	manager, _ := NewRetentionManager(config)
	defer manager.Shutdown()

	payload := map[string]interface{}{"key": "value", "num": 123.0}
	dp, err := manager.StoreData("metrics", "host1", payload)
	if err != nil {
		t.Fatalf("StoreData failed: %v", err)
	}

	retrieved, err := manager.GetData(dp.ID)
	if err != nil {
		t.Fatalf("GetData failed: %v", err)
	}

	// JSON unmarshal to interface{} map usually makes numbers float64
	m, ok := retrieved.(map[string]interface{})
	if !ok {
		t.Fatalf("retrieved data is not a map")
	}

	if m["key"] != "value" {
		t.Errorf("expected 'value', got %v", m["key"])
	}
}

func TestCompression(t *testing.T) {
	config := Config{
		HotRetentionDays:  7,
		EnableCompression: true,
		CompressionLevel:  6,
	}
	manager, _ := NewRetentionManager(config)
	defer manager.Shutdown()

	// Enable compression on policy
	policy := manager.GetRetentionPolicy("metrics")
	policy.EnableCompression = true
	manager.UpdatePolicy(policy)

	// Create a repetitive string to ensure compression reduces size
	payload := map[string]interface{}{"long_string": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
	dp, err := manager.StoreData("metrics", "host1", payload)
	if err != nil {
		t.Fatalf("StoreData failed: %v", err)
	}

	if !dp.Compressed {
		t.Error("DataPoint should be compressed")
	}

	// Verify retrieval works
	retrieved, err := manager.GetData(dp.ID)
	if err != nil {
		t.Fatalf("GetData failed: %v", err)
	}

	m, ok := retrieved.(map[string]interface{})
	if !ok || m["long_string"] != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Error("Retrieved data mismatch")
	}
}

func TestPersistence(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "retention_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	config := Config{
		HotRetentionDays: 7,
		StoragePath:      tmpDir,
	}

	manager1, _ := NewRetentionManager(config)
	dp, _ := manager1.StoreData("metrics", "host1", map[string]interface{}{"foo": "bar"})
	manager1.Shutdown() // Should save state

	// Create new manager from same path
	manager2, _ := NewRetentionManager(config)
	defer manager2.Shutdown()

	// Check if DataPoint metadata exists
	// Access internal field for test
	manager2.mu.RLock()
	dp2, ok := manager2.data[dp.ID]
	manager2.mu.RUnlock()
	
	if !ok {
		t.Fatal("DataPoint metadata not restored")
	}

	if dp2.Source != "host1" {
		t.Errorf("Restored metadata mismatch")
	}

	// Check if Data payload exists
	retrieved, err := manager2.GetData(dp.ID)
	if err != nil {
		t.Fatalf("GetData failed on restored manager: %v", err)
	}

	m, ok := retrieved.(map[string]interface{})
	if !ok || m["foo"] != "bar" {
		t.Errorf("Retrieved data mismatch after restore")
	}
}

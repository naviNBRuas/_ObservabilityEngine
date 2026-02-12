package continuousprofiler

import (
	"testing"
	"time"
)

func TestNewProfiler(t *testing.T) {
	config := &Config{
		EnableCPU:       true,
		EnableMemory:    true,
		EnableGoroutine: true,
		SamplingRate:    100 * time.Millisecond,
		ProfileDuration: 50 * time.Millisecond,
	}
	
	profiler := NewProfiler(config)
	
	if profiler == nil {
		t.Fatal("profiler is nil")
	}
}

func waitForProfile(t *testing.T, p *Profiler, profileType string) *Profile {
	timeout := time.After(1 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			t.Fatalf("timed out waiting for %s profile", profileType)
			return nil
		case <-ticker.C:
			profile, _ := p.GetProfile(profileType)
			if profile != nil {
				return profile
			}
		}
	}
}

func TestStartStopProfiling(t *testing.T) {
	config := &Config{
		EnableCPU:       true,
		SamplingRate:    20 * time.Millisecond,
		ProfileDuration: 10 * time.Millisecond,
	}
	
	profiler := NewProfiler(config)
	
	err := profiler.Start()
	if err != nil {
		t.Fatalf("failed to start: %v", err)
	}
	
	// Wait for at least one profile to ensure it's running
	waitForProfile(t, profiler, "cpu")
	
	err = profiler.Stop()
	if err != nil {
		t.Fatalf("failed to stop: %v", err)
	}
}

func TestGetCPUProfile(t *testing.T) {
	config := &Config{
		EnableCPU:       true,
		SamplingRate:    20 * time.Millisecond,
		ProfileDuration: 10 * time.Millisecond,
	}
	
	profiler := NewProfiler(config)
	defer profiler.Stop()
	
	profiler.Start()
	
	profile := waitForProfile(t, profiler, "cpu")
	
	if profile.Type != "cpu" {
		t.Errorf("expected type cpu, got %s", profile.Type)
	}
}

func TestGetMemoryProfile(t *testing.T) {
	config := &Config{
		EnableMemory: true,
		SamplingRate: 20 * time.Millisecond,
	}
	
	profiler := NewProfiler(config)
	defer profiler.Stop()
	
	profiler.Start()
	
	profile := waitForProfile(t, profiler, "memory")
	
	if profile.Type != "memory" {
		t.Errorf("expected type memory, got %s", profile.Type)
	}
}

func TestGetGoroutineProfile(t *testing.T) {
	config := &Config{
		EnableGoroutine: true,
		SamplingRate:    20 * time.Millisecond,
	}
	
	profiler := NewProfiler(config)
	defer profiler.Stop()
	
	profiler.Start()
	
	profile := waitForProfile(t, profiler, "goroutine")
	
	if profile.Type != "goroutine" {
		t.Errorf("expected type goroutine, got %s", profile.Type)
	}
}

func TestGetBlockProfile(t *testing.T) {
	config := &Config{
		EnableBlock:  true,
		SamplingRate: 20 * time.Millisecond,
	}
	
	profiler := NewProfiler(config)
	defer profiler.Stop()
	
	profiler.Start()
	
	profile := waitForProfile(t, profiler, "block")
	
	if profile.Type != "block" {
		t.Errorf("expected type block, got %s", profile.Type)
	}
}

func TestGetMutexProfile(t *testing.T) {
	config := &Config{
		EnableMutex:  true,
		SamplingRate: 20 * time.Millisecond,
	}
	
	profiler := NewProfiler(config)
	defer profiler.Stop()
	
	profiler.Start()
	
	profile := waitForProfile(t, profiler, "mutex")
	
	if profile.Type != "mutex" {
		t.Errorf("expected type mutex, got %s", profile.Type)
	}
}

func TestGetStats(t *testing.T) {
	config := &Config{
		EnableCPU:    true,
		EnableMemory: true,
		SamplingRate: 20 * time.Millisecond,
		ProfileDuration: 10 * time.Millisecond,
	}
	
	profiler := NewProfiler(config)
	defer profiler.Stop()
	
	profiler.Start()
	time.Sleep(100 * time.Millisecond)
	
	stats := profiler.GetStats()
	
	if stats == nil {
		t.Fatal("stats is nil")
	}
	if stats["running"] != true {
		t.Error("expected running to be true")
	}
}
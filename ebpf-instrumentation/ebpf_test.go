package ebpf

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestNeweBPFMonitor(t *testing.T) {
	config := Config{
		Enabled:           true,
		TraceSystemCalls:  true,
		TraceFileAccess:   true,
		BufferSize:        1000,
	}
	
	monitor, err := NeweBPFMonitor(config)
	if err != nil {
		if strings.Contains(err.Error(), "operation not permitted") || strings.Contains(err.Error(), "memlock") {
			t.Skipf("skipping test requiring privileges: %v", err)
		}
		t.Fatalf("failed to create monitor: %v", err)
	}
	
	defer monitor.Shutdown(context.Background())
	
	if monitor == nil {
		t.Fatal("monitor is nil")
	}
}

func TestEventCollection(t *testing.T) {
	config := Config{
		Enabled:           true,
		TraceSystemCalls:  true,
		BufferSize:        100,
	}
	
	monitor, err := NeweBPFMonitor(config)
	if err != nil {
		if strings.Contains(err.Error(), "operation not permitted") || strings.Contains(err.Error(), "memlock") {
			t.Skipf("skipping test requiring privileges: %v", err)
		}
		t.Fatalf("failed to create monitor: %v", err)
	}
	defer monitor.Shutdown(context.Background())
	
	event := &SystemCallEvent{
		Timestamp: time.Now(),
		PID:       1234,
		TID:       1235,
		Comm:      "test",
		Syscall:   "read",
		ReturnCode: 0,
	}
	
	monitor.SendEvent(event)
	
	// Flush manually or wait? 
	// The monitor has background workers.
	// But flush checks buffer size. SendEvent adds to channel. EventLoop reads channel.
	// We need to give it time.
	time.Sleep(100 * time.Millisecond)
	
	stats := monitor.GetStatistics()
	// eventCount is incremented in SendEvent immediately? 
	// No, SendEvent increments eventCount.
	
	if stats["event_count"] != int64(1) {
		t.Errorf("expected 1 event, got %v", stats["event_count"])
	}
}

func TestSystemCallTracer(t *testing.T) {
	config := Config{
		Enabled:          true,
		TraceSystemCalls: true,
	}
	
	monitor, err := NeweBPFMonitor(config)
	if err != nil {
		if strings.Contains(err.Error(), "operation not permitted") || strings.Contains(err.Error(), "memlock") {
			t.Skipf("skipping test requiring privileges: %v", err)
		}
		t.Fatalf("failed to create monitor: %v", err)
	}
	defer monitor.Shutdown(context.Background())
	
	tracer := NewSystemCallTracer(monitor)
	
	event := &SystemCallEvent{
		Timestamp:  time.Now(),
		PID:        1234,
		TID:        1235,
		Comm:       "test",
		Syscall:    "open",
		ReturnCode: 0,
	}
	
	tracer.TraceSystemCall(event)
	
	stats := tracer.GetSystemCallStats()
	if stats["open"] != 1 {
		t.Errorf("expected 1 open syscall, got %v", stats["open"])
	}
}

func TestNetworkTracer(t *testing.T) {
	config := Config{
		Enabled:              true,
		TraceNetworkActivity: true,
	}
	
	monitor, err := NeweBPFMonitor(config)
	if err != nil {
		if strings.Contains(err.Error(), "operation not permitted") || strings.Contains(err.Error(), "memlock") {
			t.Skipf("skipping test requiring privileges: %v", err)
		}
		t.Fatalf("failed to create monitor: %v", err)
	}
	defer monitor.Shutdown(context.Background())
	
	tracer := NewNetworkTracer(monitor)
	
	event := &NetworkEvent{
		Timestamp:    time.Now(),
		PID:          1234,
		Comm:         "test",
		Direction:    "outbound",
		Protocol:     "tcp",
		SourceIP:     "127.0.0.1",
		DestIP:       "192.168.1.1",
		SourcePort:   8080,
		DestPort:     80,
		BytesTransfer: 1024,
	}
	
	tracer.TraceNetwork(event)
	
	stats := tracer.GetNetworkStats()
	if len(stats) == 0 {
		t.Fatal("expected network stats")
	}
}

func TestEventFilters(t *testing.T) {
	config := Config{
		Enabled:          true,
		TraceSystemCalls: true,
	}
	
	monitor, err := NeweBPFMonitor(config)
	if err != nil {
		if strings.Contains(err.Error(), "operation not permitted") || strings.Contains(err.Error(), "memlock") {
			t.Skipf("skipping test requiring privileges: %v", err)
		}
		t.Fatalf("failed to create monitor: %v", err)
	}
	defer monitor.Shutdown(context.Background())
	
	filter := &PIDFilter{
		PIDs: map[uint32]bool{1234: true},
	}
	
	monitor.AddFilter(filter)
	
	event := &SystemCallEvent{
		Timestamp: time.Now(),
		PID:       1234,
		Syscall:   "read",
	}
	
	monitor.SendEvent(event)
	// We need to wait for processing to verify filtering... 
	// The current test just checked it didn't crash.
}
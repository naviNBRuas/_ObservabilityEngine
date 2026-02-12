package ebpf

import (
	"fmt"
	"sync"
	"time"
)

// Event represents a system event captured by eBPF
type Event interface {
	GetTimestamp() time.Time
	GetPID() uint32
	GetComm() string
	GetEventType() string
}

// SystemCallEvent represents a system call
type SystemCallEvent struct {
	Timestamp  time.Time
	PID        uint32
	TID        uint32
	Comm       string
	Syscall    string
	ReturnCode int64
	Duration   time.Duration
	Args       [6]uint64
}

func (e *SystemCallEvent) GetTimestamp() time.Time { return e.Timestamp }
func (e *SystemCallEvent) GetPID() uint32          { return e.PID }
func (e *SystemCallEvent) GetComm() string         { return e.Comm }
func (e *SystemCallEvent) GetEventType() string    { return "syscall" }

// FileAccessEvent represents a file system access
type FileAccessEvent struct {
	Timestamp   time.Time
	PID         uint32
	Comm        string
	Operation   string // "open", "read", "write", "close"
	Filename    string
	Flags       int32
	Duration    time.Duration
	ReturnCode  int64
}

func (e *FileAccessEvent) GetTimestamp() time.Time { return e.Timestamp }
func (e *FileAccessEvent) GetPID() uint32          { return e.PID }
func (e *FileAccessEvent) GetComm() string         { return e.Comm }
func (e *FileAccessEvent) GetEventType() string    { return "file_access" }

// NetworkEvent represents network activity
type NetworkEvent struct {
	Timestamp    time.Time
	PID          uint32
	Comm         string
	Direction    string // "inbound", "outbound"
	Protocol     string // "tcp", "udp"
	SourceIP     string
	DestIP       string
	SourcePort   uint16
	DestPort     uint16
	BytesTransfer uint64
	Duration     time.Duration
}

func (e *NetworkEvent) GetTimestamp() time.Time { return e.Timestamp }
func (e *NetworkEvent) GetPID() uint32          { return e.PID }
func (e *NetworkEvent) GetComm() string         { return e.Comm }
func (e *NetworkEvent) GetEventType() string    { return "network" }

// ProcessEvent represents process creation/exit
type ProcessEvent struct {
	Timestamp     time.Time
	PID           uint32
	PPID          uint32
	Comm          string
	EventType     string // "fork", "exec", "exit"
	ExitCode      int32
	UID           uint32
	GID           uint32
	Filename      string
	Args          []string
}

func (e *ProcessEvent) GetTimestamp() time.Time { return e.Timestamp }
func (e *ProcessEvent) GetPID() uint32          { return e.PID }
func (e *ProcessEvent) GetComm() string         { return e.Comm }
func (e *ProcessEvent) GetEventType() string    { return "process" }

// DiskIOEvent represents disk I/O activity
type DiskIOEvent struct {
	Timestamp      time.Time
	PID            uint32
	Comm           string
	Operation      string // "read", "write"
	Device         string
	Sector         uint64
	BytesTransfer  uint64
	Duration       time.Duration
}

func (e *DiskIOEvent) GetTimestamp() time.Time { return e.Timestamp }
func (e *DiskIOEvent) GetPID() uint32          { return e.PID }
func (e *DiskIOEvent) GetComm() string         { return e.Comm }
func (e *DiskIOEvent) GetEventType() string    { return "disk_io" }

// MemoryEvent represents memory activity
type MemoryEvent struct {
	Timestamp      time.Time
	PID            uint32
	Comm           string
	Operation      string // "alloc", "free"
	Size           uint64
	VirtualAddress uint64
	PageFaults     uint64
	Duration       time.Duration
}

func (e *MemoryEvent) GetTimestamp() time.Time { return e.Timestamp }
func (e *MemoryEvent) GetPID() uint32          { return e.PID }
func (e *MemoryEvent) GetComm() string         { return e.Comm }
func (e *MemoryEvent) GetEventType() string    { return "memory" }

// SystemCallTracer provides system call tracing
type SystemCallTracer struct {
	monitor *eBPFMonitor
	syscalls map[string]int64
	mu       sync.RWMutex
}

// NewSystemCallTracer creates a new system call tracer
func NewSystemCallTracer(monitor *eBPFMonitor) *SystemCallTracer {
	return &SystemCallTracer{
		monitor: monitor,
		syscalls: make(map[string]int64),
	}
}

// TraceSystemCall records a system call
func (t *SystemCallTracer) TraceSystemCall(event *SystemCallEvent) {
	t.monitor.SendEvent(event)
	
	t.mu.Lock()
	t.syscalls[event.Syscall]++
	t.mu.Unlock()
}

// GetSystemCallStats returns system call statistics
func (t *SystemCallTracer) GetSystemCallStats() map[string]int64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	stats := make(map[string]int64)
	for k, v := range t.syscalls {
		stats[k] = v
	}
	return stats
}

// NetworkTracer provides network activity tracing
type NetworkTracer struct {
	monitor      *eBPFMonitor
	connections  map[string]*ConnectionStats
	mu           sync.RWMutex
}

// ConnectionStats tracks connection statistics
type ConnectionStats struct {
	Protocol      string
	SourceIP      string
	DestIP        string
	BytesSent     uint64
	BytesReceived uint64
	Connections   int64
}

// NewNetworkTracer creates a new network tracer
func NewNetworkTracer(monitor *eBPFMonitor) *NetworkTracer {
	return &NetworkTracer{
		monitor:     monitor,
		connections: make(map[string]*ConnectionStats),
	}
}

// TraceNetwork records network activity
func (t *NetworkTracer) TraceNetwork(event *NetworkEvent) {
	t.monitor.SendEvent(event)
	
	t.mu.Lock()
	key := fmt.Sprintf("%s:%s:%s", event.Protocol, event.SourceIP, event.DestIP)
	if stats, ok := t.connections[key]; ok {
		stats.BytesSent += event.BytesTransfer
		stats.Connections++
	} else {
		t.connections[key] = &ConnectionStats{
			Protocol:      event.Protocol,
			SourceIP:      event.SourceIP,
			DestIP:        event.DestIP,
			BytesSent:     event.BytesTransfer,
			Connections:   1,
		}
	}
	t.mu.Unlock()
}

// GetNetworkStats returns network statistics
func (t *NetworkTracer) GetNetworkStats() map[string]*ConnectionStats {
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	stats := make(map[string]*ConnectionStats)
	for k, v := range t.connections {
		stats[k] = v
	}
	return stats
}

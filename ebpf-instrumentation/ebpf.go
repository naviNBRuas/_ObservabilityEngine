// Package ebpf provides eBPF-based kernel-level monitoring and instrumentation.
package ebpf

//go:generate go run github.com/cilium/ebpf/cmd/bpf2go -target amd64 -go-package ebpf -cflags "-I./bpf/headers -I/usr/include/x86_64-linux-gnu" bpfProcess bpf/process.c

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/perf"
	"github.com/cilium/ebpf/rlimit"
)

// eBPFMonitor provides kernel-level observability
type eBPFMonitor struct {
	config         Config
	programs       map[string]*eBPFProgram
	events         chan interface{}
	eventBuffer    []interface{}
	filters        []EventFilter
	mu             sync.RWMutex
	
	// Performance tracking
	eventCount     int64
	droppedEvents  int64
	
	// Background processing
	shutdown       chan struct{}
	wg             sync.WaitGroup

	// eBPF specific
	bpfObjs        *bpfProcessObjects
	links          []link.Link
	perfReader     *perf.Reader
	outputChan     chan interface{}
}

// Config configures the eBPF monitor
type Config struct {
	// Core settings
	Enabled              bool
	KernelVersionCheck   bool
	
	// Monitoring targets
	TraceSystemCalls     bool
	TraceFileAccess      bool
	TraceNetworkActivity bool
	TraceProcessCreation bool
	TraceDiskI_O         bool
	TraceMemoryActivity  bool
	
	// Performance
	BufferSize           int
	FlushInterval        time.Duration
	PerMapBufferSize     int
	
	// Sampling
	TraceFilterByUID     []int
	TraceFilterByPID     []int
	TraceFilterByCommand []string
	
	// Output
	OutputFormat         string // "json", "text"
	RingBufferSize       int
}

// eBPFProgram represents a loaded eBPF program
type eBPFProgram struct {
	Name             string
	Enabled          bool
	EventCount       int64
	LastUpdated      time.Time
	AttachedProbes   []Probe
	Maps             map[string]interface{}
}

// Probe represents an attached eBPF probe
type Probe struct {
	Name      string
	Type      ProbeType
	Target    string
	Offset    uint64
	Enabled   bool
}

// ProbeType represents the type of probe
type ProbeType string

const (
	ProbeTypeKprobe   ProbeType = "kprobe"
	ProbeTypeKretprobe ProbeType = "kretprobe"
	ProbeTypeUprobe   ProbeType = "uprobe"
	ProbeTypeUretprobe ProbeType = "uretprobe"
	ProbeTypeTracepoint ProbeType = "tracepoint"
)

// rawProcessEvent matches C struct layout
type rawProcessEvent struct {
	Timestamp uint64
	Pid       uint32
	Ppid      uint32
	Uid       uint32
	Gid       uint32
	Comm      [16]byte
	Filename  [256]byte
}

// EventFilter allows filtering events
type EventFilter interface {
	Match(event Event) bool
}

// PIDFilter filters events by process ID
type PIDFilter struct {
	PIDs map[uint32]bool
}

func (f *PIDFilter) Match(event Event) bool {
	return f.PIDs[event.GetPID()]
}

// NeweBPFMonitor creates a new eBPF monitor
func NeweBPFMonitor(config Config) (*eBPFMonitor, error) {
	if !config.Enabled {
		return nil, fmt.Errorf("eBPF monitoring is disabled")
	}
	
	if config.BufferSize == 0 {
		config.BufferSize = 10000
	}
	
	if config.FlushInterval == 0 {
		config.FlushInterval = 5 * time.Second
	}
	
	// Allow the current process to lock memory for eBPF resources.
	if err := rlimit.RemoveMemlock(); err != nil {
		return nil, fmt.Errorf("failed to remove memlock limit: %v", err)
	}
	
	monitor := &eBPFMonitor{
		config:      config,
		programs:    make(map[string]*eBPFProgram),
		events:      make(chan interface{}, config.BufferSize),
		eventBuffer: make([]interface{}, 0, config.BufferSize),
		filters:     []EventFilter{},
		shutdown:    make(chan struct{}),
		outputChan:  make(chan interface{}, config.BufferSize),
	}
	
	// Load eBPF programs
	if err := monitor.loadPrograms(); err != nil {
		// Clean up partial load
		monitor.Shutdown(context.Background())
		return nil, fmt.Errorf("failed to load eBPF programs: %w", err)
	}
	
	// Start background workers
	monitor.wg.Add(2)
	go monitor.eventLoop()
	go monitor.flushWorker()

	// Start Perf Reader if configured
	if monitor.perfReader != nil {
		monitor.wg.Add(1)
		go monitor.readPerfEvents()
	}
	
	return monitor, nil
}

// loadPrograms loads eBPF programs based on configuration
func (m *eBPFMonitor) loadPrograms() error {
	m.bpfObjs = &bpfProcessObjects{}
	
	// Only load if Process Monitoring is enabled (as we only implemented that for now)
	if m.config.TraceProcessCreation {
		if err := loadBpfProcessObjects(m.bpfObjs, nil); err != nil {
			return fmt.Errorf("loading objects: %v", err)
		}
		
		// Attach kprobe
		kp, err := link.Kprobe("sys_execve", m.bpfObjs.KprobeExecve, nil)
		if err != nil {
			return fmt.Errorf("attaching kprobe: %v", err)
		}
		m.links = append(m.links, kp)
		
		// Initialize Perf Reader
		rd, err := perf.NewReader(m.bpfObjs.Events, os.Getpagesize())
		if err != nil {
			return fmt.Errorf("creating perf reader: %v", err)
		}
		m.perfReader = rd
		
		prog := &eBPFProgram{
			Name:    "sys_execve",
			Enabled: true,
			AttachedProbes: []Probe{{
				Name:   "sys_execve",
				Type:   ProbeTypeKprobe,
				Target: "sys_execve",
				Enabled: true,
			}},
		}
		m.programs["process"] = prog
	}
	
	return nil
}

// AddFilter adds an event filter
func (m *eBPFMonitor) AddFilter(filter EventFilter) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.filters = append(m.filters, filter)
}

// SendEvent sends an event for processing
func (m *eBPFMonitor) SendEvent(event interface{}) {
	select {
	case m.events <- event:
		m.mu.Lock()
		m.eventCount++
		m.mu.Unlock()
	default:
		m.mu.Lock()
		m.droppedEvents++
		m.mu.Unlock()
	}
}

// readPerfEvents reads from the perf buffer
func (m *eBPFMonitor) readPerfEvents() {
	defer m.wg.Done()
	
	for {
		record, err := m.perfReader.Read()
		if err != nil {
			if errors.Is(err, perf.ErrClosed) {
				return
			}
			log.Printf("Error reading perf event: %v", err)
			continue
		}
		
		if record.LostSamples > 0 {
			m.mu.Lock()
			m.droppedEvents += int64(record.LostSamples)
			m.mu.Unlock()
			continue
		}
		
		var raw rawProcessEvent
		if err := binary.Read(bytes.NewReader(record.RawSample), binary.LittleEndian, &raw); err != nil {
			log.Printf("Error parsing event: %v", err)
			continue
		}
		
		// Convert to ProcessEvent
		event := &ProcessEvent{
			Timestamp: time.Unix(0, int64(raw.Timestamp)), // Approximation if ktime matches
			PID:       raw.Pid,
			PPID:      raw.Ppid,
			UID:       raw.Uid,
			GID:       raw.Gid,
			Comm:      string(bytes.TrimRight(raw.Comm[:], "\x00")),
			Filename:  string(bytes.TrimRight(raw.Filename[:], "\x00")),
			EventType: "exec",
		}
		
		m.SendEvent(event)
	}
}

// eventLoop processes events from the ring buffer
func (m *eBPFMonitor) eventLoop() {
	defer m.wg.Done()
	
	for {
		select {
		case event := <-m.events:
			if event == nil {
				return
			}
			
			// Apply filters
			shouldInclude := true
			if ebpfEvent, ok := event.(Event); ok {
				for _, filter := range m.filters {
					if !filter.Match(ebpfEvent) {
						shouldInclude = false
						break
					}
				}
			}
			
			if shouldInclude {
				m.eventBuffer = append(m.eventBuffer, event)
			}
			
			// Flush if buffer is full
			if len(m.eventBuffer) >= m.config.BufferSize {
				m.flush()
			}
			
		case <-m.shutdown:
			return
		}
	}
}

// flushWorker periodically flushes events
func (m *eBPFMonitor) flushWorker() {
	defer m.wg.Done()
	
	ticker := time.NewTicker(m.config.FlushInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			m.flush()
		case <-m.shutdown:
			m.flush() // Final flush
			return
		}
	}
}

// flush processes and exports accumulated events
func (m *eBPFMonitor) flush() {
	m.mu.Lock()
	if len(m.eventBuffer) == 0 {
		m.mu.Unlock()
		return
	}
	
	events := make([]interface{}, len(m.eventBuffer))
	copy(events, m.eventBuffer)
	m.eventBuffer = m.eventBuffer[:0]
	m.mu.Unlock()
	
	// Process events (send to backend, aggregate, etc.)
	for _, event := range events {
		select {
		case m.outputChan <- event:
		default:
			m.mu.Lock()
			m.droppedEvents++
			m.mu.Unlock()
		}
	}
}

// Events returns the channel to receive events
func (m *eBPFMonitor) Events() <-chan interface{} {
	return m.outputChan
}

// GetStatistics returns monitoring statistics
func (m *eBPFMonitor) GetStatistics() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	return map[string]interface{}{
		"event_count":    m.eventCount,
		"dropped_events": m.droppedEvents,
		"buffer_size":    len(m.eventBuffer),
		"programs":       len(m.programs),
	}
}

// Shutdown gracefully shuts down the monitor
func (m *eBPFMonitor) Shutdown(ctx context.Context) error {
	close(m.shutdown)
	
	if m.perfReader != nil {
		m.perfReader.Close()
	}
	
	for _, l := range m.links {
		l.Close()
	}
	
	if m.bpfObjs != nil {
		m.bpfObjs.Close()
	}
	
	done := make(chan struct{})
	go func() {
		m.wg.Wait()
		close(done)
	}()
	
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

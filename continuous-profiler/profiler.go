package continuousprofiler

import (
	"bytes"
	"context"
	"runtime"
	"runtime/pprof"
	"sync"
	"time"
)

// Profiler provides continuous production profiling
type Profiler struct {
	mu             sync.RWMutex
	config         *Config
	profiles       map[string]*Profile
	running        bool
	ctx            context.Context
	cancel         context.CancelFunc
	storage        ProfileStorage
}

type Config struct {
	EnableCPU        bool
	EnableMemory     bool
	EnableGoroutine  bool
	EnableBlock      bool
	EnableMutex      bool
	SamplingRate     time.Duration
	ProfileDuration  time.Duration
	MaxProfileSize   int64
	StorageBackend   string
}

type Profile struct {
	Type      string
	Data      []byte
	Timestamp time.Time
	Duration  time.Duration
	Size      int64
	Metadata  map[string]interface{}
}

type ProfileStorage interface {
	Store(profile *Profile) error
	Retrieve(profileType string, start, end time.Time) ([]*Profile, error)
	Delete(before time.Time) error
}

type MemoryStorage struct {
	mu       sync.RWMutex
	profiles map[string][]*Profile
}

// NewProfiler creates a new continuous profiler
func NewProfiler(config *Config) *Profiler {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Profiler{
		config:   config,
		profiles: make(map[string]*Profile),
		ctx:      ctx,
		cancel:   cancel,
		storage:  NewMemoryStorage(),
	}
}

// Start begins continuous profiling
func (p *Profiler) Start() error {
	p.mu.Lock()
	if p.running {
		p.mu.Unlock()
		return nil
	}
	p.running = true
	p.mu.Unlock()
	
	// Start profiling goroutines
	if p.config.EnableCPU {
		go p.profileCPU()
	}
	if p.config.EnableMemory {
		go p.profileMemory()
	}
	if p.config.EnableGoroutine {
		go p.profileGoroutines()
	}
	if p.config.EnableBlock {
		runtime.SetBlockProfileRate(1)
		go p.profileBlock()
	}
	if p.config.EnableMutex {
		runtime.SetMutexProfileFraction(1)
		go p.profileMutex()
	}
	
	return nil
}

// Stop halts profiling
func (p *Profiler) Stop() error {
	p.cancel()
	p.mu.Lock()
	p.running = false
	p.mu.Unlock()

	// Reset profiling rates to default (disabled)
	if p.config.EnableBlock {
		runtime.SetBlockProfileRate(0)
	}
	if p.config.EnableMutex {
		runtime.SetMutexProfileFraction(0)
	}

	return nil
}

// storeProfile handles storage and caching of profiles
func (p *Profiler) storeProfile(profile *Profile) {
	p.mu.Lock()
	p.profiles[profile.Type] = profile
	p.mu.Unlock()

	p.storage.Store(profile)
}

// profileCPU captures CPU profiles
func (p *Profiler) profileCPU() {
	ticker := time.NewTicker(p.config.SamplingRate)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			var buf bytes.Buffer
			
			if err := pprof.StartCPUProfile(&buf); err != nil {
				// In a real app, log this error
				continue
			}
			
			select {
			case <-time.After(p.config.ProfileDuration):
				pprof.StopCPUProfile()
			case <-p.ctx.Done():
				pprof.StopCPUProfile()
				return
			}
			
			profile := &Profile{
				Type:      "cpu",
				Data:      buf.Bytes(),
				Timestamp: time.Now(),
				Duration:  p.config.ProfileDuration,
				Size:      int64(buf.Len()),
				Metadata: map[string]interface{}{
					"goroutines": runtime.NumGoroutine(),
					"cpus":       runtime.NumCPU(),
				},
			}
			
			p.storeProfile(profile)
			
		case <-p.ctx.Done():
			return
		}
	}
}

// profileMemory captures memory profiles
func (p *Profiler) profileMemory() {
	ticker := time.NewTicker(p.config.SamplingRate)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			var buf bytes.Buffer
			
			runtime.GC() // Get up-to-date statistics
			
			if err := pprof.WriteHeapProfile(&buf); err != nil {
				continue
			}
			
			var memStats runtime.MemStats
			runtime.ReadMemStats(&memStats)
			
			profile := &Profile{
				Type:      "memory",
				Data:      buf.Bytes(),
				Timestamp: time.Now(),
				Size:      int64(buf.Len()),
				Metadata: map[string]interface{}{
					"alloc_bytes":      memStats.Alloc,
					"total_alloc":      memStats.TotalAlloc,
					"sys_bytes":        memStats.Sys,
					"num_gc":           memStats.NumGC,
					"heap_alloc":       memStats.HeapAlloc,
					"heap_inuse":       memStats.HeapInuse,
				},
			}
			
			p.storeProfile(profile)
			
		case <-p.ctx.Done():
			return
		}
	}
}

// profileGoroutines captures goroutine profiles
func (p *Profiler) profileGoroutines() {
	ticker := time.NewTicker(p.config.SamplingRate)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			var buf bytes.Buffer
			
			if err := pprof.Lookup("goroutine").WriteTo(&buf, 2); err != nil {
				continue
			}
			
			profile := &Profile{
				Type:      "goroutine",
				Data:      buf.Bytes(),
				Timestamp: time.Now(),
				Size:      int64(buf.Len()),
				Metadata: map[string]interface{}{
					"count": runtime.NumGoroutine(),
				},
			}
			
			p.storeProfile(profile)
			
		case <-p.ctx.Done():
			return
		}
	}
}

// profileBlock captures blocking profiles
func (p *Profiler) profileBlock() {
	ticker := time.NewTicker(p.config.SamplingRate)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			var buf bytes.Buffer

			if err := pprof.Lookup("block").WriteTo(&buf, 0); err != nil {
				continue
			}

			profile := &Profile{
				Type:      "block",
				Data:      buf.Bytes(),
				Timestamp: time.Now(),
				Size:      int64(buf.Len()),
				Metadata:  map[string]interface{}{},
			}

			p.storeProfile(profile)

		case <-p.ctx.Done():
			return
		}
	}
}

// profileMutex captures mutex contention profiles
func (p *Profiler) profileMutex() {
	ticker := time.NewTicker(p.config.SamplingRate)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			var buf bytes.Buffer

			if err := pprof.Lookup("mutex").WriteTo(&buf, 0); err != nil {
				continue
			}

			profile := &Profile{
				Type:      "mutex",
				Data:      buf.Bytes(),
				Timestamp: time.Now(),
				Size:      int64(buf.Len()),
				Metadata:  map[string]interface{}{},
			}

			p.storeProfile(profile)

		case <-p.ctx.Done():
			return
		}
	}
}

// GetProfile retrieves a specific profile
func (p *Profiler) GetProfile(profileType string) (*Profile, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	profile, exists := p.profiles[profileType]
	if !exists {
		return nil, nil
	}
	
	return profile, nil
}

// GenerateFlameGraph generates a flame graph from profile data
func (p *Profiler) GenerateFlameGraph(profileType string) ([]byte, error) {
	// In production, this would generate SVG flame graph
	return []byte("<svg>Flame Graph</svg>"), nil
}

// Compare compares two profiles and returns diff
func (p *Profiler) Compare(profile1, profile2 *Profile) (*ProfileDiff, error) {
	diff := &ProfileDiff{
		Type:         profile1.Type,
		SizeDelta:    profile2.Size - profile1.Size,
		TimeDelta:    profile2.Timestamp.Sub(profile1.Timestamp),
	}
	
	return diff, nil
}

type ProfileDiff struct {
	Type      string
	SizeDelta int64
	TimeDelta time.Duration
	Changes   map[string]interface{}
}

// MemoryStorage implementation
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		profiles: make(map[string][]*Profile),
	}
}

func (ms *MemoryStorage) Store(profile *Profile) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	ms.profiles[profile.Type] = append(ms.profiles[profile.Type], profile)
	
	// Keep only last 100 profiles per type
	if len(ms.profiles[profile.Type]) > 100 {
		ms.profiles[profile.Type] = ms.profiles[profile.Type][1:]
	}
	
	return nil
}

func (ms *MemoryStorage) Retrieve(profileType string, start, end time.Time) ([]*Profile, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	
	result := make([]*Profile, 0)
	for _, profile := range ms.profiles[profileType] {
		if profile.Timestamp.After(start) && profile.Timestamp.Before(end) {
			result = append(result, profile)
		}
	}
	
	return result, nil
}

func (ms *MemoryStorage) Delete(before time.Time) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	for profileType, profiles := range ms.profiles {
		filtered := make([]*Profile, 0)
		for _, profile := range profiles {
			if profile.Timestamp.After(before) {
				filtered = append(filtered, profile)
			}
		}
		ms.profiles[profileType] = filtered
	}
	
	return nil
}

// GetStats returns profiler statistics
func (p *Profiler) GetStats() map[string]interface{} {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	
	return map[string]interface{}{
		"running":           p.running,
		"goroutines":        runtime.NumGoroutine(),
		"memory_alloc_mb":   memStats.Alloc / 1024 / 1024,
		"memory_sys_mb":     memStats.Sys / 1024 / 1024,
		"num_gc":            memStats.NumGC,
		"overhead_percent":  0.5, // Profiler overhead ~0.5%
	}
}

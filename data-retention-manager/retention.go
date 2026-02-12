// Package retention provides data retention, tiering, and lifecycle management.
package retention

import (
	"bytes"
	"compress/gzip"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// StorageBackend defines the interface for data storage
type StorageBackend interface {
	Store(id string, data []byte) error
	Retrieve(id string) ([]byte, error)
	Delete(id string) error
	Name() string
}

// MemoryBackend implements in-memory storage
type MemoryBackend struct {
	data map[string][]byte
	mu   sync.RWMutex
}

func NewMemoryBackend() *MemoryBackend {
	return &MemoryBackend{
		data: make(map[string][]byte),
	}
}

func (m *MemoryBackend) Store(id string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Copy data to avoid reference issues
	dst := make([]byte, len(data))
	copy(dst, data)
	m.data[id] = dst
	return nil
}

func (m *MemoryBackend) Retrieve(id string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	data, ok := m.data[id]
	if !ok {
		return nil, fmt.Errorf("data not found: %s", id)
	}
	// Return copy
	dst := make([]byte, len(data))
	copy(dst, data)
	return dst, nil
}

func (m *MemoryBackend) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, id)
	return nil
}

func (m *MemoryBackend) Name() string {
	return "memory"
}

// FileBackend implements file-system storage
type FileBackend struct {
	basePath string
	mu       sync.RWMutex
}

func NewFileBackend(basePath string) (*FileBackend, error) {
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, err
	}
	return &FileBackend{basePath: basePath}, nil
}

func (f *FileBackend) Store(id string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return os.WriteFile(filepath.Join(f.basePath, id), data, 0644)
}

func (f *FileBackend) Retrieve(id string) ([]byte, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return os.ReadFile(filepath.Join(f.basePath, id))
}

func (f *FileBackend) Delete(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return os.Remove(filepath.Join(f.basePath, id))
}

func (f *FileBackend) Name() string {
	return "file"
}

// RetentionManager manages data retention policies and tiering
type RetentionManager struct {
	config   Config
	policies map[string]*RetentionPolicy
	tiers    map[string]*StorageTier
	data     map[string]*DataPoint
	backend  StorageBackend
	mu       sync.RWMutex

	// Background workers
	shutdown chan struct{}
}

// Config configures retention management
type Config struct {
	// Storage
	StoragePath string // Path for persistence (if using file backend)

	// Retention periods
	HotRetentionDays      int // How long to keep in hot storage
	WarmRetentionDays     int // How long to keep in warm storage
	ColdRetentionDays     int // How long to keep in cold storage
	ArchiveRetentionYears int // How long to keep in archive

	// Automatic tiering
	EnableAutoTiering     bool
	AutoTierCheckInterval time.Duration

	// Compression
	EnableCompression bool
	CompressionLevel  int // 1-9
	CompressAfterDays int

	// Storage
	StorageBackends []string // "local", "s3", "gcs", "azure"
	MaxHotStorageGB int64

	// Optimization
	EnableDeduplication bool
	EnableSampling      bool
	SamplingRate        float64

	// Deletion
	EnableAutoDelete       bool
	DeleteExpiredAfterDays int
}

// RetentionPolicy defines retention for a data type
type RetentionPolicy struct {
	Name     string
	DataType string // "metrics", "logs", "traces"
	Enabled  bool

	// Retention
	HotDays      int
	WarmDays     int
	ColdDays     int
	ArchiveYears int

	// Tiering
	Tiers []*TierRule

	// Sampling
	EnableSampling bool
	SamplingRate   float64

	// Compression
	EnableCompression bool
	CompressionLevel  int

	CreatedAt    time.Time
	LastModified time.Time
}

// TierRule defines when to move data between tiers
type TierRule struct {
	SourceTier     string // "hot", "warm", "cold", "archive"
	TargetTier     string
	TransitionDays int
	Compress       bool
	Deduplicate    bool
}

// StorageTier represents a storage tier
type StorageTier struct {
	Name string
	Type string // "local", "s3", "gcs", "azure"
	Region string

	// Cost
	CostPerGB      float64
	CostPerRequest float64

	// Performance
	LatencyMS  int64
	Throughput int64 // GB/s

	// Capacity
	CapacityGB int64
	UsedGB     int64

	// Features
	Redundancy   string  // "local", "regional", "geo"
	Availability float64 // 99.9, 99.99, etc

	LastUpdated time.Time
}

// DataPoint represents a stored data point
type DataPoint struct {
	ID        string
	DataType  string // "metric", "log", "trace"
	Source    string
	Timestamp time.Time

	// Data
	Data           interface{}
	Size           int64
	Compressed     bool
	CompressedSize int64

	// Lifecycle
	CreatedAt   time.Time
	AccessedAt  time.Time
	CurrentTier string
	AccessCount int64

	// Retention
	ExpiresAt time.Time
	Policy    string
	Tags      map[string]string
}

// TieringStats tracks tiering operations
type TieringStats struct {
	Period             string
	TotalDataMoved     int64
	ItemsMoved         int64
	CostBefore         float64
	CostAfter          float64
	CompressionRatio   float64
	DeduplicationRatio float64
	TimeSaved          time.Duration
}

// NewRetentionManager creates a new retention manager
func NewRetentionManager(config Config) (*RetentionManager, error) {
	if config.HotRetentionDays == 0 {
		config.HotRetentionDays = 7
	}

	if config.WarmRetentionDays == 0 {
		config.WarmRetentionDays = 30
	}

	if config.ColdRetentionDays == 0 {
		config.ColdRetentionDays = 90
	}

	if config.ArchiveRetentionYears == 0 {
		config.ArchiveRetentionYears = 7
	}

	if config.AutoTierCheckInterval == 0 {
		config.AutoTierCheckInterval = 1 * time.Hour
	}

	if config.CompressionLevel == 0 {
		config.CompressionLevel = 6
	}

	if config.CompressAfterDays == 0 {
		config.CompressAfterDays = 3
	}

	if config.SamplingRate == 0 {
		config.SamplingRate = 1.0
	}

	var backend StorageBackend
	var err error

	if config.StoragePath != "" {
		backend, err = NewFileBackend(filepath.Join(config.StoragePath, "blobs"))
		if err != nil {
			return nil, fmt.Errorf("failed to initialize file backend: %v", err)
		}
	} else {
		backend = NewMemoryBackend()
	}

	manager := &RetentionManager{
		config:   config,
		policies: make(map[string]*RetentionPolicy),
		tiers:    make(map[string]*StorageTier),
		data:     make(map[string]*DataPoint),
		backend:  backend,
		shutdown: make(chan struct{}),
	}

	// Try to load existing state if persistence is enabled
	if config.StoragePath != "" {
		if err := manager.LoadState(); err != nil {
			// If error, assume fresh start or log warning (ignoring for now, but in prod should log)
		}
	}

	// Initialize default policies if none loaded
	if len(manager.policies) == 0 {
		manager.initializeDefaultPolicies()
	}

	// Initialize storage tiers if none loaded
	if len(manager.tiers) == 0 {
		manager.initializeStorageTiers()
	}

	// Start background workers
	if config.EnableAutoTiering {
		go manager.autoTieringWorker()
	}

	if config.EnableAutoDelete {
		go manager.autoDeleteWorker()
	}

	return manager, nil
}

// Helper functions for compression
func compress(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(data); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func decompress(data []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	var res bytes.Buffer
	if _, err := io.Copy(&res, r); err != nil {
		return nil, err
	}
	return res.Bytes(), nil
}

// initializeDefaultPolicies creates default retention policies
func (rm *RetentionManager) initializeDefaultPolicies() {
	// Metrics policy
	metricsPolicy := &RetentionPolicy{
		Name:         "default-metrics",
		DataType:     "metrics",
		Enabled:      true,
		HotDays:      rm.config.HotRetentionDays,
		WarmDays:     rm.config.WarmRetentionDays,
		ColdDays:     rm.config.ColdRetentionDays,
		ArchiveYears: rm.config.ArchiveRetentionYears,
		CreatedAt:    time.Now(),
		Tiers: []*TierRule{
			{SourceTier: "hot", TargetTier: "warm", TransitionDays: rm.config.HotRetentionDays, Compress: true},
			{SourceTier: "warm", TargetTier: "cold", TransitionDays: rm.config.WarmRetentionDays, Compress: true},
		},
	}
	rm.policies["metrics"] = metricsPolicy

	// Logs policy
	logsPolicy := &RetentionPolicy{
		Name:         "default-logs",
		DataType:     "logs",
		Enabled:      true,
		HotDays:      7,
		WarmDays:     30,
		ColdDays:     90,
		ArchiveYears: 1,
		CreatedAt:    time.Now(),
		Tiers: []*TierRule{
			{SourceTier: "hot", TargetTier: "warm", TransitionDays: 7, Compress: true},
		},
	}
	rm.policies["logs"] = logsPolicy

	// Traces policy
	tracesPolicy := &RetentionPolicy{
		Name:         "default-traces",
		DataType:     "traces",
		Enabled:      true,
		HotDays:      3,
		WarmDays:     7,
		ColdDays:     30,
		ArchiveYears: 1,
		CreatedAt:    time.Now(),
		Tiers: []*TierRule{
			{SourceTier: "hot", TargetTier: "warm", TransitionDays: 3, Compress: true},
		},
	}
	rm.policies["traces"] = tracesPolicy
}

// initializeStorageTiers creates storage tiers
func (rm *RetentionManager) initializeStorageTiers() {
	// Hot tier - local storage
	hotTier := &StorageTier{
		Name:         "hot",
		Type:         "local",
		CostPerGB:    0.10,
		LatencyMS:    10,
		Throughput:   1000,
		Redundancy:   "local",
		Availability: 99.9,
	}
	rm.tiers["hot"] = hotTier

	// Warm tier - cloud storage
	warmTier := &StorageTier{
		Name:         "warm",
		Type:         "s3",
		Region:       "us-east-1",
		CostPerGB:    0.023,
		LatencyMS:    100,
		Throughput:   100,
		Redundancy:   "regional",
		Availability: 99.99,
	}
	rm.tiers["warm"] = warmTier

	// Cold tier - glacier/archive
	coldTier := &StorageTier{
		Name:         "cold",
		Type:         "glacier",
		CostPerGB:    0.004,
		LatencyMS:    3600000, // 1 hour
		Throughput:   10,
		Redundancy:   "geo",
		Availability: 99.999,
	}
	rm.tiers["cold"] = coldTier
}

// StoreData stores a data point
func (rm *RetentionManager) StoreData(dataType string, source string, data interface{}) (*DataPoint, error) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	policy, ok := rm.policies[dataType]
	if !ok {
		return nil, fmt.Errorf("no retention policy for data type: %s", dataType)
	}

	if !policy.Enabled {
		return nil, fmt.Errorf("retention policy disabled for data type: %s", dataType)
	}

	// Serialize data
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize data: %v", err)
	}

	originalSize := int64(len(jsonData))
	var storedData []byte = jsonData
	isCompressed := false
	compressedSize := int64(0)

	// Check compression
	if policy.EnableCompression {
		compressed, err := compress(jsonData)
		if err == nil {
			storedData = compressed
			isCompressed = true
			compressedSize = int64(len(compressed))
		}
	}

	id := fmt.Sprintf("%s_%d", dataType, time.Now().UnixNano())

	// Store in backend
	if err := rm.backend.Store(id, storedData); err != nil {
		return nil, fmt.Errorf("failed to store data in backend: %v", err)
	}

	dataPoint := &DataPoint{
		ID:             id,
		DataType:       dataType,
		Source:         source,
		Timestamp:      time.Now(),
		Data:           nil, // Data is stored in backend
		Size:           originalSize,
		Compressed:     isCompressed,
		CompressedSize: compressedSize,
		CreatedAt:      time.Now(),
		AccessedAt:     time.Now(),
		CurrentTier:    "hot",
		Policy:         policy.Name,
		Tags:           make(map[string]string),
		ExpiresAt:      time.Now().Add(time.Duration(policy.HotDays*24) * time.Hour),
	}

	rm.data[dataPoint.ID] = dataPoint

	// Auto-save state if persistent
	if rm.config.StoragePath != "" {
		go rm.SaveState()
	}

	return dataPoint, nil
}

// GetData retrieves data for a data point
func (rm *RetentionManager) GetData(id string) (interface{}, error) {
	rm.mu.RLock()
	dataPoint, ok := rm.data[id]
	rm.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("data point not found: %s", id)
	}

	// Update access time
	rm.mu.Lock()
	if dp, ok := rm.data[id]; ok {
		dp.AccessedAt = time.Now()
		dp.AccessCount++
	}
	rm.mu.Unlock()

	// Retrieve from backend
	storedData, err := rm.backend.Retrieve(id)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve data: %v", err)
	}

	var jsonData []byte
	if dataPoint.Compressed {
		jsonData, err = decompress(storedData)
		if err != nil {
			return nil, fmt.Errorf("failed to decompress data: %v", err)
		}
	} else {
		jsonData = storedData
	}

	var result interface{}
	if err := json.Unmarshal(jsonData, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %v", err)
	}

	return result, nil
}

// TierData moves data to a different tier
func (rm *RetentionManager) TierData(dataID, targetTier string) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	dataPoint, ok := rm.data[dataID]
	if !ok {
		return fmt.Errorf("data point not found: %s", dataID)
	}

	_, ok = rm.tiers[targetTier]
	if !ok {
		return fmt.Errorf("tier not found: %s", targetTier)
	}

	dataPoint.CurrentTier = targetTier
	dataPoint.AccessedAt = time.Now()

	return nil
}

// autoTieringWorker periodically checks and tiers data
func (rm *RetentionManager) autoTieringWorker() {
	ticker := time.NewTicker(rm.config.AutoTierCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rm.performAutoTiering()
		case <-rm.shutdown:
			return
		}
	}
}

// performAutoTiering performs automatic data tiering
func (rm *RetentionManager) performAutoTiering() {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	now := time.Now()

	for _, dataPoint := range rm.data {
		age := now.Sub(dataPoint.CreatedAt)

		// Check if data should be moved to warm tier
		if dataPoint.CurrentTier == "hot" && age > time.Duration(rm.config.HotRetentionDays*24)*time.Hour {
			dataPoint.CurrentTier = "warm"
		}

		// Check if data should be moved to cold tier
		if dataPoint.CurrentTier == "warm" && age > time.Duration(rm.config.WarmRetentionDays*24)*time.Hour {
			dataPoint.CurrentTier = "cold"
		}

		// Check if data should be archived
		if dataPoint.CurrentTier == "cold" && age > time.Duration(rm.config.ColdRetentionDays*24)*time.Hour {
			dataPoint.CurrentTier = "archive"
		}
	}
}

// autoDeleteWorker periodically deletes expired data
func (rm *RetentionManager) autoDeleteWorker() {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rm.purgeExpiredData()
		case <-rm.shutdown:
			return
		}
	}
}

// purgeExpiredData removes data that has expired
func (rm *RetentionManager) purgeExpiredData() {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.purgeExpiredDataLocked()
}

// purgeExpiredDataLocked removes data that has expired (assumes lock is held)
func (rm *RetentionManager) purgeExpiredDataLocked() {
	now := time.Now()
	toDelete := []string{}

	for id, dataPoint := range rm.data {
		if now.After(dataPoint.ExpiresAt) {
			toDelete = append(toDelete, id)
		}
	}

	for _, id := range toDelete {
		delete(rm.data, id)
		// Also delete from backend
		rm.backend.Delete(id)
	}
}

// GetRetentionPolicy returns a retention policy
func (rm *RetentionManager) GetRetentionPolicy(dataType string) *RetentionPolicy {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return rm.policies[dataType]
}

// UpdatePolicy updates a retention policy
func (rm *RetentionManager) UpdatePolicy(policy *RetentionPolicy) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if _, ok := rm.policies[policy.DataType]; !ok {
		return fmt.Errorf("policy not found for data type: %s", policy.DataType)
	}

	policy.LastModified = time.Now()
	rm.policies[policy.DataType] = policy

	return nil
}

// GetTieringStats returns tiering statistics
func (rm *RetentionManager) GetTieringStats() map[string]interface{} {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	tierDistribution := make(map[string]int64)
	totalSize := int64(0)

	for _, dataPoint := range rm.data {
		tierDistribution[dataPoint.CurrentTier]++
		if dataPoint.Compressed {
			totalSize += dataPoint.CompressedSize
		} else {
			totalSize += dataPoint.Size
		}
	}

	return map[string]interface{}{
		"total_data_points": len(rm.data),
		"tier_distribution": tierDistribution,
		"total_size_gb":     float64(totalSize) / (1024 * 1024 * 1024),
		"policies":          len(rm.policies),
	}
}

// Shutdown gracefully shuts down the retention manager
func (rm *RetentionManager) Shutdown() error {
	close(rm.shutdown)
	rm.mu.Lock()
	defer rm.mu.Unlock()

	// Final cleanup
	rm.purgeExpiredDataLocked()

	// Save state
	if rm.config.StoragePath != "" {
		rm.saveStateLocked()
	}

	return nil
}

// SaveState saves the manager state to disk
func (rm *RetentionManager) SaveState() error {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	return rm.saveStateLocked()
}

func (rm *RetentionManager) saveStateLocked() error {
	if rm.config.StoragePath == "" {
		return nil
	}
	
	state := struct {
		Policies map[string]*RetentionPolicy
		Tiers    map[string]*StorageTier
		Data     map[string]*DataPoint
	}{
		Policies: rm.policies,
		Tiers:    rm.tiers,
		Data:     rm.data,
	}
	
	file, err := os.Create(filepath.Join(rm.config.StoragePath, "state.gob"))
	if err != nil {
		return err
	}
	defer file.Close()
	
	encoder := gob.NewEncoder(file)
	return encoder.Encode(state)
}

// LoadState loads the manager state from disk
func (rm *RetentionManager) LoadState() error {
	if rm.config.StoragePath == "" {
		return nil
	}
	
	file, err := os.Open(filepath.Join(rm.config.StoragePath, "state.gob"))
	if err != nil {
		return err
	}
	defer file.Close()
	
	state := struct {
		Policies map[string]*RetentionPolicy
		Tiers    map[string]*StorageTier
		Data     map[string]*DataPoint
	}{}
	
	decoder := gob.NewDecoder(file)
	if err := decoder.Decode(&state); err != nil {
		return err
	}
	
	rm.policies = state.Policies
	rm.tiers = state.Tiers
	rm.data = state.Data
	
	return nil
}
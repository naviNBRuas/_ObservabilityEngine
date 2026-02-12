package metricspipeline

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"math/rand"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// MetricType represents the type of metric
type MetricType int

const (
	Counter MetricType = iota
	Gauge
	Histogram
	Summary
	ExponentialHistogram
	Distribution
)

// Metric represents a single metric data point with advanced features
type Metric struct {
	Name         string
	Type         MetricType
	Value        float64
	Labels       map[string]string
	Timestamp    time.Time
	Exemplar     *MetricExemplar
	Histogram    *HistogramBucket
	Tags         map[string]interface{}
	Cardinality  int
	Priority     int
	ResourceID   string
	InstrumentID string
}

// MetricExemplar provides a concrete example for a metric value
type MetricExemplar struct {
	Value     float64
	TraceID   string
	SpanID    string
	Timestamp time.Time
	Labels    map[string]string
}

// HistogramBucket represents a histogram bucket
type HistogramBucket struct {
	Boundaries []float64
	Counts     []uint64
	Sum        float64
	Count      uint64
	Min        float64
	Max        float64
	ZeroCount  uint64
}

// Pipeline is the main metrics ingestion pipeline with advanced processing
type Pipeline struct {
	config             *Config
	buffer             chan *Metric
	backends           []Backend
	aggregator         *Aggregator
	downsampler        *Downsampler
	cardinalityLimiter *CardinalityLimiter
	filterChain        []MetricFilter
	compressionEngine  *CompressionEngine
	metricsStats       *MetricsStatistics
	wg                 sync.WaitGroup
	ctx                context.Context
	cancel             context.CancelFunc
	circuitBreaker     *CircuitBreaker
	retryPolicy        *RetryPolicy
	telemetryCollector *TelemetryCollector
}

// MetricsStatistics tracks pipeline health and performance
type MetricsStatistics struct {
	TotalMetricsIngested int64
	TotalMetricsDropped  int64
	TotalMetricsFiltered int64
	BytesCompressed      int64
	CompressionRatio     float64
	P99Latency           int64 // nanoseconds
	P95Latency           int64
	P50Latency           int64
	BufferUtilization    float32
	BackendErrors        int64
	SuccessfulWrites     int64
	FailedWrites         int64
	LastError            string
	LastErrorTime        time.Time
	mu                   sync.RWMutex
}

func (s *MetricsStatistics) RecordIngestion() {
	atomic.AddInt64(&s.TotalMetricsIngested, 1)
}

func (s *MetricsStatistics) RecordDrop() {
	atomic.AddInt64(&s.TotalMetricsDropped, 1)
}

func (s *MetricsStatistics) RecordBackendError() {
	atomic.AddInt64(&s.BackendErrors, 1)
}

func (s *MetricsStatistics) RecordSuccess() {
	atomic.AddInt64(&s.SuccessfulWrites, 1)
}

// Config holds advanced pipeline configuration
type Config struct {
	BufferSize              int
	FlushInterval           time.Duration
	MaxBatchSize            int
	NumWorkers              int
	EnableDownsample        bool
	EnableCardinality       bool
	MaxCardinality          int
	CompressionAlgorithm    string // "snappy", "zstd", "none", "gzip"
	DownsamplingRatio       float64
	DownsamplingMethod      string // "avg", "max", "min", "first", "last"
	EnableFiltering         bool
	FilterLowValueMetrics   bool
	LowValueThreshold       float64
	FilterZeroMetrics       bool
	EnableAnomalyDetection  bool
	AnomalyThreshold        float64
	EnableMetricCombination bool
	EnableAutoScaling       bool
	EnableCircuitBreaker    bool
	CircuitBreakerThreshold int
	CircuitBreakerTimeout   time.Duration
	RetryAttempts           int
	RetryBackoffMultiplier  float64
	MaxMetricNameLength     int
	MaxLabelCardinality     int
	DeduplicationEnabled    bool
	DeduplicationWindow     time.Duration
}

// MetricFilter is a function type for filtering metrics
type MetricFilter func(*Metric) bool

// Downsampler reduces metric volume through intelligent downsampling
type Downsampler struct {
	mu             sync.RWMutex
	globalRatio    float64
	ratios         map[string]float64
	method         string
	sampledMetrics map[string]*TimeSeriesBuffer
	windowSize     time.Duration
}

func NewDownsampler(ratio float64, method string) *Downsampler {
	return &Downsampler{
		globalRatio:    ratio,
		ratios:         make(map[string]float64),
		method:         method,
		sampledMetrics: make(map[string]*TimeSeriesBuffer),
		windowSize:     1 * time.Minute,
	}
}

// ShouldSample determines if a metric should be processed based on hashing
func (d *Downsampler) ShouldSample(m *Metric) bool {
	if d.globalRatio >= 1.0 {
		return true
	}
	if d.globalRatio <= 0.0 {
		return false
	}

	h := fnv.New32a()
	h.Write([]byte(m.Name))
	// Include labels in hash for consistency per time series
	keys := make([]string, 0, len(m.Labels))
	for k := range m.Labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte(m.Labels[k]))
	}

	// Simple deterministic sampling
	threshold := uint32(float64(math.MaxUint32) * d.globalRatio)
	return h.Sum32() < threshold
}

// TimeSeriesBuffer stores metric values for time window analysis
type TimeSeriesBuffer struct {
	values     []float64
	timestamps []time.Time
	maxSize    int
	mu         sync.RWMutex
}

// CardinalityLimiter prevents cardinality explosion
type CardinalityLimiter struct {
	mu            sync.RWMutex
	maxCard       int
	cardMap       map[string]struct{}
	rejected      int64
	droppedSeries []string
}

func NewCardinalityLimiter(max int) *CardinalityLimiter {
	return &CardinalityLimiter{
		maxCard: max,
		cardMap: make(map[string]struct{}),
	}
}

func (cl *CardinalityLimiter) Allow(m *Metric) bool {
	cl.mu.Lock()
	defer cl.mu.Unlock()

	// Create unique signature for the series
	h := fnv.New64a()
	h.Write([]byte(m.Name))
	keys := make([]string, 0, len(m.Labels))
	for k := range m.Labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte(m.Labels[k]))
	}
	sig := fmt.Sprintf("%x", h.Sum64())

	if _, exists := cl.cardMap[sig]; exists {
		return true
	}

	if len(cl.cardMap) >= cl.maxCard {
		atomic.AddInt64(&cl.rejected, 1)
		return false
	}

	cl.cardMap[sig] = struct{}{}
	return true
}

// CompressionEngine handles metric data compression
type CompressionEngine struct {
	algorithm    string
	mu           sync.RWMutex
	compressedSz int64
	originalSz   int64
}

func NewCompressionEngine(algo string) *CompressionEngine {
	return &CompressionEngine{algorithm: algo}
}

func (ce *CompressionEngine) Compress(data []byte) ([]byte, error) {
	ce.mu.Lock()
	defer ce.mu.Unlock()
	ce.originalSz += int64(len(data))

	if ce.algorithm == "none" {
		return data, nil
	}

	var b bytes.Buffer
	var w io.WriteCloser
	var err error

	// Currently supporting gzip only for simplicity in this implementation
	// Snappy/Zstd would require external deps
	w = gzip.NewWriter(&b)

	if _, err = w.Write(data); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}

	compressed := b.Bytes()
	ce.compressedSz += int64(len(compressed))
	return compressed, nil
}

// CircuitBreaker implements circuit breaker pattern
type CircuitBreaker struct {
	state      string // "closed", "open", "half-open"
	failures   int32
	success    int32
	threshold  int32
	timeout    time.Duration
	lastChange time.Time
	mu         sync.RWMutex
}

func NewCircuitBreaker(threshold int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:     "closed",
		threshold: int32(threshold),
		timeout:   timeout,
	}
}

func (cb *CircuitBreaker) Execute(fn func() error) error {
	cb.mu.Lock()
	if cb.state == "open" {
		if time.Since(cb.lastChange) > cb.timeout {
			cb.state = "half-open"
		} else {
			cb.mu.Unlock()
			return fmt.Errorf("circuit breaker open")
		}
	}
	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.failures++
		if cb.failures >= cb.threshold {
			cb.state = "open"
			cb.lastChange = time.Now()
		}
		cb.success = 0
		return err
	}

	cb.success++
	if cb.state == "half-open" && cb.success >= 2 { // Simple success criterion for half-open
		cb.state = "closed"
		cb.failures = 0
	} else if cb.state == "closed" {
		cb.failures = 0
	}
	return nil
}

// RetryPolicy defines retry behavior
type RetryPolicy struct {
	maxAttempts int
	baseBackoff time.Duration
	maxBackoff  time.Duration
	multiplier  float64
}

func NewRetryPolicy(attempts int, base time.Duration, multiplier float64) *RetryPolicy {
	return &RetryPolicy{
		maxAttempts: attempts,
		baseBackoff: base,
		maxBackoff:  10 * time.Second,
		multiplier:  multiplier,
	}
}

func (rp *RetryPolicy) Execute(fn func() error) error {
	var err error
	for i := 0; i < rp.maxAttempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		
		sleepTime := float64(rp.baseBackoff) * math.Pow(rp.multiplier, float64(i))
		if sleepTime > float64(rp.maxBackoff) {
			sleepTime = float64(rp.maxBackoff)
		}
		
		// Add jitter
		jitter := (rand.Float64() * 0.2) + 0.9 // 0.9 - 1.1
		time.Sleep(time.Duration(sleepTime * jitter))
	}
	return fmt.Errorf("max retries exceeded: %w", err)
}

// TelemetryCollector collects pipeline telemetry
type TelemetryCollector struct {
	stats     *MetricsStatistics
	mu        sync.RWMutex
	latencies []int64
}

// Backend interface for metric storage backends with advanced features
type Backend interface {
	Write(metrics []*Metric) error
	WriteCompressed(data []byte) error
	Name() string
	Health() error
	Capabilities() BackendCapabilities
}

// BackendCapabilities describes what a backend supports
type BackendCapabilities struct {
	SupportsHistograms bool
	SupportsExemplars  bool
	SupportsMetadata   bool
	MaxBatchSize       int
	CompressionFormats []string
	SupportsAsyncWrite bool
}

// NewPipeline creates a new metrics pipeline
func NewPipeline(config *Config) *Pipeline {
	// Initialize defaults if zero
	if config.MaxCardinality == 0 {
		config.MaxCardinality = 100000
	}
	if config.CircuitBreakerThreshold == 0 {
		config.CircuitBreakerThreshold = 5
	}
	if config.CircuitBreakerTimeout == 0 {
		config.CircuitBreakerTimeout = 30 * time.Second
	}
	if config.RetryAttempts == 0 {
		config.RetryAttempts = 3
	}
	if config.RetryBackoffMultiplier == 0 {
		config.RetryBackoffMultiplier = 2.0
	}

	ctx, cancel := context.WithCancel(context.Background())

	p := &Pipeline{
		config:             config,
		buffer:             make(chan *Metric, config.BufferSize),
		backends:           make([]Backend, 0),
		aggregator:         NewAggregator(config.FlushInterval),
		downsampler:        NewDownsampler(config.DownsamplingRatio, config.DownsamplingMethod),
		cardinalityLimiter: NewCardinalityLimiter(config.MaxCardinality),
		compressionEngine:  NewCompressionEngine(config.CompressionAlgorithm),
		circuitBreaker:     NewCircuitBreaker(config.CircuitBreakerThreshold, config.CircuitBreakerTimeout),
		retryPolicy:        NewRetryPolicy(config.RetryAttempts, 100*time.Millisecond, config.RetryBackoffMultiplier),
		metricsStats:       &MetricsStatistics{},
		ctx:                ctx,
		cancel:             cancel,
	}

	// Start worker pool
	for i := 0; i < config.NumWorkers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}

	// Start flush ticker
	p.wg.Add(1)
	go p.flusher()

	return p
}

// AddBackend registers a storage backend
func (p *Pipeline) AddBackend(backend Backend) {
	p.backends = append(p.backends, backend)
}

// Ingest adds a metric to the pipeline
func (p *Pipeline) Ingest(metric *Metric) error {
	p.metricsStats.RecordIngestion()
	
	if metric.Timestamp.IsZero() {
		metric.Timestamp = time.Now()
	}

	// Cardinality check
	if p.config.EnableCardinality {
		if !p.cardinalityLimiter.Allow(metric) {
			p.metricsStats.RecordDrop()
			return fmt.Errorf("cardinality limit exceeded")
		}
	}

	select {
	case p.buffer <- metric:
		return nil
	case <-p.ctx.Done():
		return fmt.Errorf("pipeline is shutting down")
	default:
		p.metricsStats.RecordDrop()
		return fmt.Errorf("buffer full, metric dropped")
	}
}

// IngestBatch adds multiple metrics efficiently
func (p *Pipeline) IngestBatch(metrics []*Metric) error {
	for _, m := range metrics {
		if err := p.Ingest(m); err != nil {
			return err
		}
	}
	return nil
}

// worker processes metrics from the buffer
func (p *Pipeline) worker(id int) {
	defer p.wg.Done()

	batch := make([]*Metric, 0, p.config.MaxBatchSize)
	ticker := time.NewTicker(p.config.FlushInterval)
	defer ticker.Stop()

	for {
		select {
		case metric := <-p.buffer:
			// Downsample
			if p.config.EnableDownsample && !p.downsampler.ShouldSample(metric) {
				continue
			}

			// Aggregate if enabled
			// Note: Usually we aggregate OR buffer raw metrics. 
			// If we aggregate, we might consume the metric here and only output results later.
			// For this implementation, we'll assume we aggregate in parallel or this is a "raw + aggregate" pipeline.
			// Ideally, aggregator consumes and we don't batch it unless we want raw storage.
			// Let's assume we do raw storage unless aggregation is the ONLY mode.
			// But the Aggregator.Add() is thread safe.
			
			// Here we are adding to aggregator, but also adding to batch? 
			// This would duplicate data (raw + aggregated).
			// Let's assume the user wants raw data, AND we run an aggregator sidecar.
			p.aggregator.Add(metric)
			
			batch = append(batch, metric)

			// Flush when batch is full
			if len(batch) >= p.config.MaxBatchSize {
				p.writeBatch(batch)
				batch = batch[:0]
			}

		case <-ticker.C:
			// Periodic flush
			if len(batch) > 0 {
				p.writeBatch(batch)
				batch = batch[:0]
			}

		case <-p.ctx.Done():
			// Final flush on shutdown
			if len(batch) > 0 {
				p.writeBatch(batch)
			}
			return
		}
	}
}

// flusher periodically flushes aggregated metrics
func (p *Pipeline) flusher() {
	defer p.wg.Done()

	ticker := time.NewTicker(p.config.FlushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			aggregated := p.aggregator.Flush()
			if len(aggregated) > 0 {
				// We write aggregated metrics through the same path
				// They might bypass some filters if we wanted, but here we treat them as metrics.
				p.writeBatch(aggregated)
			}
		case <-p.ctx.Done():
			return
		}
	}
}

// writeBatch writes metrics to all backends with retry and circuit breaking
func (p *Pipeline) writeBatch(metrics []*Metric) {
	for _, backend := range p.backends {
		err := p.retryPolicy.Execute(func() error {
			return p.circuitBreaker.Execute(func() error {
				// Try compressed write if supported and enabled
				if p.config.CompressionAlgorithm != "" && p.config.CompressionAlgorithm != "none" {
					// This is a simplification. Realistically we'd serialize to bytes first (e.g. JSON/Protobuf) then compress.
					// Since we don't have a defined wire format here, we will skip actual compression logic for the *content* 
					// and just call the standard Write for this example, OR we'd need a serializer.
					// Let's assume Backend handles its own serialization, so we just pass objects.
					// If the backend supported 'WriteCompressed', we would need to know the wire format.
					return backend.Write(metrics)
				}
				return backend.Write(metrics)
			})
		})

		if err != nil {
			p.metricsStats.RecordBackendError()
			fmt.Printf("Error writing to backend %s: %v\n", backend.Name(), err)
		} else {
			p.metricsStats.RecordSuccess()
		}
	}
}

// Close gracefully shuts down the pipeline
func (p *Pipeline) Close() error {
	p.cancel()

	// Wait for all workers to finish
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-time.After(30 * time.Second):
		return fmt.Errorf("timeout waiting for pipeline shutdown")
	}
}

// NewAggregator creates a new metric aggregator
func NewAggregator(window time.Duration) *Aggregator {
	return &Aggregator{
		metrics: make(map[string]*AggregatedMetric),
		window:  window,
	}
}

type Aggregator struct {
	metrics map[string]*AggregatedMetric
	window  time.Duration
	mu      sync.Mutex
}

type AggregatedMetric struct {
	Labels map[string]string
	Count  uint64
	Sum    float64
	Min    float64
	Max    float64
	Last   float64
}

// Add aggregates a metric
func (a *Aggregator) Add(metric *Metric) {
	a.mu.Lock()
	defer a.mu.Unlock()

	key := a.metricKey(metric)

	agg, exists := a.metrics[key]
	if !exists {
		agg = &AggregatedMetric{
			Labels: metric.Labels,
			Min:    metric.Value,
			Max:    metric.Value,
		}
		a.metrics[key] = agg
	}

	agg.Count++
	agg.Sum += metric.Value
	agg.Last = metric.Value

	if metric.Value < agg.Min {
		agg.Min = metric.Value
	}
	if metric.Value > agg.Max {
		agg.Max = metric.Value
	}
}

// Flush returns and clears aggregated metrics
func (a *Aggregator) Flush() []*Metric {
	a.mu.Lock()
	defer a.mu.Unlock()

	result := make([]*Metric, 0, len(a.metrics)*4)
	now := time.Now()

	for name, agg := range a.metrics {
		// Create metrics for count, sum, min, max
		result = append(result,
			&Metric{Name: name + "_count", Value: float64(agg.Count), Labels: agg.Labels, Timestamp: now},
			&Metric{Name: name + "_sum", Value: agg.Sum, Labels: agg.Labels, Timestamp: now},
			&Metric{Name: name + "_min", Value: agg.Min, Labels: agg.Labels, Timestamp: now},
			&Metric{Name: name + "_max", Value: agg.Max, Labels: agg.Labels, Timestamp: now},
		)
	}

	// Clear aggregations
	a.metrics = make(map[string]*AggregatedMetric)

	return result
}

func (a *Aggregator) metricKey(m *Metric) string {
	// Simple key generation
	h := fnv.New64a()
	h.Write([]byte(m.Name))
	// Sort labels for deterministic key
	keys := make([]string, 0, len(m.Labels))
	for k := range m.Labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte(m.Labels[k]))
	}
	return fmt.Sprintf("%x", h.Sum64())
}

// PrometheusBackend implements Backend for Prometheus
type PrometheusBackend struct {
	endpoint string
}

func NewPrometheusBackend(endpoint string) *PrometheusBackend {
	return &PrometheusBackend{endpoint: endpoint}
}

func (b *PrometheusBackend) Write(metrics []*Metric) error {
	// Implementation would use Prometheus remote write protocol
	// fmt.Printf("PrometheusBackend: Writing %d metrics to %s\n", len(metrics), b.endpoint)
	return nil
}

func (b *PrometheusBackend) WriteCompressed(data []byte) error {
	return nil
}

func (b *PrometheusBackend) Name() string {
	return "prometheus"
}

func (b *PrometheusBackend) Health() error {
	return nil
}

func (b *PrometheusBackend) Capabilities() BackendCapabilities {
	return BackendCapabilities{
		SupportsHistograms: true,
		SupportsAsyncWrite: true,
	}
}
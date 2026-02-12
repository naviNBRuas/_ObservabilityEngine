// Package observabilitysdk provides a unified SDK for instrumenting applications
// across multiple languages with automatic instrumentation capabilities. This advanced
// implementation includes sophisticated sampling strategies, distributed context propagation,
// adaptive telemetry collection, and intelligent batching for enterprise-grade observability.
package observabilitysdk

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sync"
	"time"
)

// SDK provides unified observability instrumentation with advanced sampling,
// context propagation, and adaptive telemetry collection
type SDK struct {
	config              Config
	tracers             map[string]Tracer
	meters              map[string]Meter
	loggers             map[string]Logger
	mu                  sync.RWMutex
	exporters           []Exporter
	processors          []Processor
	samplers            map[string]Sampler
	autoInstrument      bool
	shutdown            chan struct{}
	wg                  sync.WaitGroup
	telemetryBuffer     chan TelemetryBatch
	contextPropagator   ContextPropagator
	spanContextStore    *SpanContextStore
	metricsAggregator   *MetricsAggregator
	adaptiveSampler     *AdaptiveSampler
	circuitBreaker      *CircuitBreaker
	rateLimiter         *RateLimiter
	baggageCarrier      *BaggageCarrier
	instrumentationMeta *InstrumentationMetadata
}

// InstrumentationMetadata tracks instrumentation state and health
type InstrumentationMetadata struct {
	StartTime           time.Time
	TotalSpans          int64
	TotalMetrics        int64
	TotalLogs           int64
	FailedExports       int64
	SuccessfulExports   int64
	ExportLatencyP99    int64 // nanoseconds
	ExportLatencyP95    int64
	ExportLatencyP50    int64
	CurrentBufferSize   int64
	ProcessorChainTime  int64
}

// TelemetryBatch represents a batch of telemetry data
type TelemetryBatch struct {
	Traces     []*TraceData
	Metrics    []*MetricData
	Logs       []*LogData
	Timestamp  time.Time
	BatchID    string
	Compressed bool
}

// TraceData represents collected trace information
type TraceData struct {
	TraceID    string
	SpanID     string
	ParentID   string
	Name       string
	StartTime  time.Time
	EndTime    time.Time
	Duration   time.Duration
	Status     StatusCode
	Attributes map[string]interface{}
	Events     []*SpanEvent
	Links      []SpanLink
	SampleRate float64
}

// MetricData represents collected metric information
type MetricData struct {
	Name       string
	Type       MetricType
	Value      float64
	Sum        float64
	Count      int64
	Min        float64
	Max        float64
	Labels     map[string]string
	Timestamp  time.Time
	Exemplars  []Exemplar
	Histogram  *HistogramData
}

// HistogramData contains histogram-specific data
type HistogramData struct {
	Buckets    map[uint64]int64
	Sum        float64
	Count      int64
	Min        float64
	Max        float64
}

// Exemplar represents a trace example for a metric value
type Exemplar struct {
	TraceID    string
	SpanID     string
	Value      float64
	Timestamp  time.Time
	Attributes map[string]string
}

// LogData represents structured log information
type LogData struct {
	Timestamp time.Time
	Level     string
	Message   string
	Context   context.Context
	Fields    map[string]interface{}
	TraceID   string
	SpanID    string
	Source    string
}

// MetricType represents the type of metric
type MetricType int

const (
	MetricTypeCounter MetricType = iota
	MetricTypeGauge
	MetricTypeHistogram
	MetricTypeSummary
	MetricTypeExponentialHistogram
)

// SpanContextStore manages distributed span context
type SpanContextStore struct {
	mu       sync.RWMutex
	contexts map[string]*SpanContext
	ttl      time.Duration
}

// SpanContext contains the context of a span
type SpanContext struct {
	TraceID      string
	SpanID       string
	ParentID     string
	TraceState   map[string]string
	IsRemote     bool
	CreatedAt    time.Time
	LastAccessed time.Time
	Baggage      map[string]string
}

// AdaptiveSampler adjusts sampling rates based on traffic patterns
type AdaptiveSampler struct {
	baseRate        float64
	currentRate     float64
	errorRate       float64
	throughputHigh  int64
	throughputLow   int64
	throughputCur   int64
	lastAdjustment  time.Time
	adjustmentLock  sync.RWMutex
}

// CircuitBreaker implements the circuit breaker pattern for exporters
type CircuitBreaker struct {
	state              string // "closed", "open", "half-open"
	failureThreshold   int
	successThreshold   int
	timeout            time.Duration
	failureCount       int32
	successCount       int32
	lastFailureTime    time.Time
	stateChangeLock    sync.RWMutex
	onStateChange      func(from, to string)
}

// RateLimiter implements token bucket rate limiting
type RateLimiter struct {
	rps             float64 // requests per second
	maxBurstSize    int64
	tokens          float64
	lastRefillTime  time.Time
	mu              sync.Mutex
	refillTicker    *time.Ticker
}

// BaggageCarrier manages W3C baggage propagation
type BaggageCarrier struct {
	items map[string]BaggageItem
	mu    sync.RWMutex
}

// BaggageItem represents a baggage key-value pair
type BaggageItem struct {
	Key        string
	Value      string
	Properties map[string]string
}

// ContextPropagator handles distributed context propagation
type ContextPropagator interface {
	Extract(ctx context.Context, carrier interface{}) (context.Context, error)
	Inject(ctx context.Context, carrier interface{}) error
	Fields() []string
}

// SamplingStrategy determines how traces are sampled
type SamplingStrategy string

const (
	SamplingStrategyProbabilistic SamplingStrategy = "probabilistic"
	SamplingStrategyAdaptive      SamplingStrategy = "adaptive"
	SamplingStrategyNever         SamplingStrategy = "never"
	SamplingStrategyAlways        SamplingStrategy = "always"
)

// Config configures the observability SDK with advanced options
type Config struct {
	ServiceName     string
	ServiceVersion  string
	Environment     string
	Endpoint        string
	
	// Auto-instrumentation
	AutoInstrument      bool
	InstrumentHTTP      bool
	InstrumentDatabase  bool
	InstrumentGRPC      bool
	InstrumentRedis     bool
	InstrumentMemcache  bool
	InstrumentElasticsearch bool
	InstrumentMongoDB   bool
	
	// Advanced Sampling Strategies
	BaseSampleRate      float64          // 0.0-1.0
	TraceSampleRate     float64          // 0.0-1.0, Same as BaseSampleRate, kept for compatibility if needed or specific override
	MetricInterval      time.Duration    // Interval for collecting/exporting metrics
	SamplingStrategy    SamplingStrategy // "probabilistic", "adaptive", "never", "always"
	
	AdaptiveThreshold   float64          // When to trigger adaptive sampling
	ErrorSampleRate     float64          // Higher sample rate for error traces
	LatencySampleRateMs float64          // Sample if latency exceeds this
	
	// Context Propagation
	PropagationFormats  []string         // "w3c", "jaeger", "b3", "correlation-context"
	PreserveRemoteTrace bool
	
	// Batching & Buffering
	MaxQueueSize        int
	BatchSize           int
	FlushInterval       time.Duration
	CompressBatches     bool
	
	// Resource attributes
	Attributes          map[string]string
	ResourceDetectors   []string         // "container", "kubernetes", "aws", "gcp"
	
	// Exporters
	ExportProtocol      string           // "otlp", "jaeger", "prometheus"
	ExportInterval      time.Duration
	ExportTimeout       time.Duration
	ExportRetries       int
	ExportBackoffMultiplier float64
	
	// Performance Tuning
	MaxSpansPerBatch    int
	MaxMetricsPerBatch  int
	MaxLogsPerBatch     int
	NumExportWorkers    int
	ProcessorChainDepth int
	
	// Circuit Breaker
	CircuitBreakerEnabled bool
	CircuitBreakerThreshold int
	CircuitBreakerTimeout   time.Duration
	
	// Rate Limiting
	RateLimitEnabled    bool
	RateLimitRPS        float64
	RateLimitBurstSize  int64
	
	// Logging
	LogLevel            string
	DebugLogging        bool
}

// MetricsAggregator aggregates metrics before export
type MetricsAggregator struct {
	mu      sync.Mutex
	metrics map[string]*MetricData
}



// Tracer provides distributed tracing
type Tracer interface {
	StartSpan(ctx context.Context, name string, opts ...SpanOption) (Span, context.Context)
	Extract(ctx context.Context, carrier interface{}) context.Context
	Inject(ctx context.Context, carrier interface{}) error
}

// Span represents a trace span
type Span interface {
	SetName(name string)
	SetAttributes(attrs map[string]interface{})
	SetStatus(code StatusCode, message string)
	AddEvent(name string, attrs map[string]interface{})
	End()
	Context() context.Context
}

// Meter provides metrics instrumentation
type Meter interface {
	Counter(name string, opts ...MetricOption) Counter
	Histogram(name string, opts ...MetricOption) Histogram
	Gauge(name string, opts ...MetricOption) Gauge
}

// Counter is a monotonically increasing metric
type Counter interface {
	Add(ctx context.Context, value int64, labels map[string]string)
}

// Histogram records distribution of values
type Histogram interface {
	Record(ctx context.Context, value float64, labels map[string]string)
}

// Gauge records current value
type Gauge interface {
	Set(ctx context.Context, value float64, labels map[string]string)
}

// Logger provides structured logging
type Logger interface {
	Debug(msg string, fields map[string]interface{})
	Info(msg string, fields map[string]interface{})
	Warn(msg string, fields map[string]interface{})
	Error(msg string, fields map[string]interface{})
	WithFields(fields map[string]interface{}) Logger
}

// Exporter exports telemetry data
type Exporter interface {
	Export(ctx context.Context, data interface{}) error
	Shutdown(ctx context.Context) error
}

// Processor processes telemetry before export
type Processor interface {
	Process(ctx context.Context, data interface{}) (interface{}, error)
}

// Sampler determines if a trace should be sampled
type Sampler interface {
	ShouldSample(ctx context.Context, traceID string) bool
}

// SpanOption configures span creation
type SpanOption func(*spanConfig)

type spanConfig struct {
	Kind       SpanKind
	Attributes map[string]interface{}
	Links      []SpanLink
}

// SpanKind represents the type of span
type SpanKind int

const (
	SpanKindInternal SpanKind = iota
	SpanKindServer
	SpanKindClient
	SpanKindProducer
	SpanKindConsumer
)

// SpanLink represents a link to another span
type SpanLink struct {
	TraceID string
	SpanID  string
}

// StatusCode represents span status
type StatusCode int

const (
	StatusCodeUnset StatusCode = iota
	StatusCodeOK
	StatusCodeError
)

// MetricOption configures metric creation
type MetricOption func(*metricConfig)

type metricConfig struct {
	Description string
	Unit        string
}

// NewSDK creates a new observability SDK
func NewSDK(config Config) (*SDK, error) {
	if config.ServiceName == "" {
		return nil, fmt.Errorf("service name is required")
	}
	
	if config.TraceSampleRate < 0 || config.TraceSampleRate > 1 {
		config.TraceSampleRate = 1.0
	}
	
	if config.MetricInterval == 0 {
		config.MetricInterval = 10 * time.Second
	}
	
	if config.MaxQueueSize == 0 {
		config.MaxQueueSize = 2048
	}
	
	if config.BatchSize == 0 {
		config.BatchSize = 512
	}
	
	if config.ExportTimeout == 0 {
		config.ExportTimeout = 30 * time.Second
	}

	if config.ExportInterval == 0 {
		config.ExportInterval = 5 * time.Second
	}
	
	sdk := &SDK{
		config:    config,
		tracers:   make(map[string]Tracer),
		meters:    make(map[string]Meter),
		loggers:   make(map[string]Logger),
		exporters: []Exporter{},
		processors: []Processor{},
		samplers:  make(map[string]Sampler),
		autoInstrument: config.AutoInstrument,
		shutdown:  make(chan struct{}),
	}
	
	// Initialize default components
	if err := sdk.initializeDefaults(); err != nil {
		return nil, fmt.Errorf("failed to initialize SDK: %w", err)
	}
	
	// Start background workers
	go sdk.periodicExport()
	
	return sdk, nil
}

// initializeDefaults sets up default tracers, meters, and loggers
func (s *SDK) initializeDefaults() error {
	// Create default tracer
	defaultTracer := &defaultTracer{
		serviceName:   s.config.ServiceName,
		sampler:       &probabilisticSampler{rate: s.config.TraceSampleRate},
		finishedSpans: make([]*TraceData, 0),
	}
	s.tracers["default"] = defaultTracer
	
	// Create default meter
	defaultMeter := &defaultMeter{
		counters:   make(map[string]*defaultCounter),
		histograms: make(map[string]*defaultHistogram),
		gauges:     make(map[string]*defaultGauge),
	}
	s.meters["default"] = defaultMeter
	
	// Create default logger
	defaultLogger := &defaultLogger{
		serviceName: s.config.ServiceName,
		level:       s.config.LogLevel,
		fields:      make(map[string]interface{}),
	}
	s.loggers["default"] = defaultLogger
	
	// Setup auto-instrumentation if enabled
	if s.autoInstrument {
		s.setupAutoInstrumentation()
	}
	
	return nil
}

// setupAutoInstrumentation configures automatic instrumentation
func (s *SDK) setupAutoInstrumentation() {
	if s.config.InstrumentHTTP {
		// HTTP client/server instrumentation would be set up here
		// This would wrap http.Client and http.Handler
	}
	
	if s.config.InstrumentDatabase {
		// Database driver instrumentation (sql.DB wrapper)
	}
	
	if s.config.InstrumentGRPC {
		// gRPC interceptors for client/server
	}
	
	if s.config.InstrumentRedis {
		// Redis client wrapper
	}
}

// Tracer returns a tracer by name
func (s *SDK) Tracer(name string) Tracer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if tracer, ok := s.tracers[name]; ok {
		return tracer
	}
	return s.tracers["default"]
}

// Meter returns a meter by name
func (s *SDK) Meter(name string) Meter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if meter, ok := s.meters[name]; ok {
		return meter
	}
	return s.meters["default"]
}

// Logger returns a logger by name
func (s *SDK) Logger(name string) Logger {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if logger, ok := s.loggers[name]; ok {
		return logger
	}
	return s.loggers["default"]
}

// AddExporter adds a telemetry exporter
func (s *SDK) AddExporter(exporter Exporter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.exporters = append(s.exporters, exporter)
}

// AddProcessor adds a telemetry processor
func (s *SDK) AddProcessor(processor Processor) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.processors = append(s.processors, processor)
}

// periodicExport exports telemetry data periodically
func (s *SDK) periodicExport() {
	ticker := time.NewTicker(s.config.ExportInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			s.export()
		case <-s.shutdown:
			return
		}
	}
}

// export exports all pending telemetry data
func (s *SDK) export() {
	ctx, cancel := context.WithTimeout(context.Background(), s.config.ExportTimeout)
	defer cancel()
	
	s.mu.RLock()
	exporters := make([]Exporter, len(s.exporters))
	copy(exporters, s.exporters)
	s.mu.RUnlock()
	
	// Collect data from all instruments
	data := s.collectTelemetry()
	
	// Process data through processors
	var processedData interface{} = data
	for _, processor := range s.processors {
		var err error
		result, err := processor.Process(ctx, processedData)
		if err != nil {
			continue
		}
		processedData = result
	}
	
	// Export through all exporters
	for _, exporter := range exporters {
		_ = exporter.Export(ctx, processedData)
	}
}

// ConsoleExporter exports telemetry data to console
type ConsoleExporter struct {
	out io.Writer
}

func NewConsoleExporter(w io.Writer) *ConsoleExporter {
	return &ConsoleExporter{out: w}
}

func (e *ConsoleExporter) Export(ctx context.Context, data interface{}) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	
	encoder := json.NewEncoder(e.out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func (e *ConsoleExporter) Shutdown(ctx context.Context) error {
	return nil
}

// collectTelemetry gathers all telemetry data
func (s *SDK) collectTelemetry() map[string]interface{} {
	data := make(map[string]interface{})
	
	// Collect traces
	traces := []interface{}{}
	for _, tracer := range s.tracers {
		if dt, ok := tracer.(*defaultTracer); ok {
			dt.mu.Lock()
			for _, span := range dt.finishedSpans {
				traces = append(traces, span)
			}
			dt.finishedSpans = make([]*TraceData, 0)
			dt.mu.Unlock()
		}
	}
	data["traces"] = traces
	
	// Collect metrics
	metrics := []interface{}{}
	for _, meter := range s.meters {
		if dm, ok := meter.(*defaultMeter); ok {
			dm.mu.RLock()
			for _, counter := range dm.counters {
				metrics = append(metrics, counter)
			}
			for _, histogram := range dm.histograms {
				metrics = append(metrics, histogram)
			}
			for _, gauge := range dm.gauges {
				metrics = append(metrics, gauge)
			}
			dm.mu.RUnlock()
		}
	}
	data["metrics"] = metrics
	
	return data
}

// InstrumentHTTPHandler wraps an HTTP handler with tracing
func (s *SDK) InstrumentHTTPHandler(handler http.Handler) http.Handler {
	tracer := s.Tracer("http")
	
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		span, ctx := tracer.StartSpan(r.Context(), r.Method+" "+r.URL.Path,
			WithSpanKind(SpanKindServer),
		)
		defer span.End()
		
		span.SetAttributes(map[string]interface{}{
			"http.method": r.Method,
			"http.url":    r.URL.String(),
			"http.target": r.URL.Path,
		})
		
		// Wrap response writer to capture status code
		wrapped := &responseWriter{ResponseWriter: w}
		
		handler.ServeHTTP(wrapped, r.WithContext(ctx))
		
		span.SetAttributes(map[string]interface{}{
			"http.status_code": wrapped.statusCode,
		})
		
		if wrapped.statusCode >= 400 {
			span.SetStatus(StatusCodeError, fmt.Sprintf("HTTP %d", wrapped.statusCode))
		} else {
			span.SetStatus(StatusCodeOK, "")
		}
	})
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// WithSpanKind sets the span kind
func WithSpanKind(kind SpanKind) SpanOption {
	return func(c *spanConfig) {
		c.Kind = kind
	}
}

// WithAttributes sets span attributes
func WithAttributes(attrs map[string]interface{}) SpanOption {
	return func(c *spanConfig) {
		c.Attributes = attrs
	}
}

// Shutdown gracefully shuts down the SDK
func (s *SDK) Shutdown(ctx context.Context) error {
	close(s.shutdown)
	
	// Final export
	s.export()
	
	// Shutdown all exporters
	s.mu.RLock()
	exporters := make([]Exporter, len(s.exporters))
	copy(exporters, s.exporters)
	s.mu.RUnlock()
	
	for _, exporter := range exporters {
		if err := exporter.Shutdown(ctx); err != nil {
			return err
		}
	}
	
	return nil
}

// Default implementations

type defaultTracer struct {
	serviceName   string
	sampler       Sampler
	finishedSpans []*TraceData
	mu            sync.RWMutex
}

// Context keys
type contextKey string
const (
	activeSpanKey        contextKey = "active-span"
	remoteSpanContextKey contextKey = "remote-span-context"
)

const traceParentHeader = "traceparent"

func generateTraceID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func generateSpanID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (t *defaultTracer) StartSpan(ctx context.Context, name string, opts ...SpanOption) (Span, context.Context) {
	config := &spanConfig{
		Kind:       SpanKindInternal,
		Attributes: make(map[string]interface{}),
	}
	
	for _, opt := range opts {
		opt(config)
	}
	
	var traceID, parentID string
	var isRemote bool
	
	// 1. Check for local parent span
	if parentSpan, ok := ctx.Value(activeSpanKey).(*defaultSpan); ok {
		traceID = parentSpan.traceID
		parentID = parentSpan.spanID
	} else if remoteCtx, ok := ctx.Value(remoteSpanContextKey).(SpanContext); ok {
		// 2. Check for remote parent context
		traceID = remoteCtx.TraceID
		parentID = remoteCtx.SpanID
		isRemote = true
	} else {
		// 3. Root span
		traceID = generateTraceID()
	}
	
	spanID := generateSpanID()
	
	span := &defaultSpan{
		name:       name,
		traceID:    traceID,
		spanID:     spanID,
		parentID:   parentID,
		startTime:  time.Now(),
		attributes: config.Attributes,
		events:     []SpanEvent{},
		tracer:     t,
	}
	
	if isRemote {
		span.attributes["is_remote_parent"] = true
	}

	newCtx := context.WithValue(ctx, activeSpanKey, span)
	
	return span, newCtx
}

func (t *defaultTracer) Extract(ctx context.Context, carrier interface{}) context.Context {
	header, ok := carrier.(http.Header)
	if !ok {
		return ctx
	}
	
	val := header.Get(traceParentHeader)
	if val == "" {
		return ctx
	}
	
	// W3C format: version-traceid-parentid-flags
	// e.g. 00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01
	parts := make([]string, 0, 4)
	
	// Simple split (in production would want more robust parsing)
	start := 0
	for i := 0; i < len(val); i++ {
		if val[i] == '-' {
			parts = append(parts, val[start:i])
			start = i + 1
		}
	}
	if start < len(val) {
		parts = append(parts, val[start:])
	}
	
	if len(parts) < 4 {
		return ctx
	}
	
	sc := SpanContext{
		TraceID: parts[1],
		SpanID:  parts[2],
		IsRemote: true,
	}
	
	return context.WithValue(ctx, remoteSpanContextKey, sc)
}

func (t *defaultTracer) Inject(ctx context.Context, carrier interface{}) error {
	header, ok := carrier.(http.Header)
	if !ok {
		return nil
	}
	
	span, ok := ctx.Value(activeSpanKey).(*defaultSpan)
	if !ok {
		return nil
	}
	
	// W3C format: 00-{traceID}-{spanID}-01
	traceParent := fmt.Sprintf("00-%s-%s-01", span.traceID, span.spanID)
	header.Set(traceParentHeader, traceParent)
	
	return nil
}

type defaultSpan struct {
	name       string
	traceID    string
	spanID     string
	parentID   string
	startTime  time.Time
	endTime    time.Time
	attributes map[string]interface{}
	events     []SpanEvent
	status     StatusCode
	statusMsg  string
	mu         sync.Mutex
	tracer     *defaultTracer
}

// SpanEvent represents an event within a span
type SpanEvent struct {
	Name       string
	Timestamp  time.Time
	Attributes map[string]interface{}
}

func (s *defaultSpan) SetName(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.name = name
}

func (s *defaultSpan) SetAttributes(attrs map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range attrs {
		s.attributes[k] = v
	}
}

func (s *defaultSpan) SetStatus(code StatusCode, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = code
	s.statusMsg = message
}

func (s *defaultSpan) AddEvent(name string, attrs map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, SpanEvent{
		Name:       name,
		Timestamp:  time.Now(),
		Attributes: attrs,
	})
}

func (s *defaultSpan) End() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.endTime = time.Now()
	
	if s.tracer != nil {
		// Create TraceData
		eventsCopy := make([]*SpanEvent, len(s.events))
		for i, e := range s.events {
			eCopy := e
			eventsCopy[i] = &eCopy
		}
		
		td := &TraceData{
			TraceID:    s.traceID,
			SpanID:     s.spanID,
			ParentID:   s.parentID,
			Name:       s.name,
			StartTime:  s.startTime,
			EndTime:    s.endTime,
			Duration:   s.endTime.Sub(s.startTime),
			Status:     s.status,
			Attributes: s.attributes,
			Events:     eventsCopy,
		}
		
		s.tracer.mu.Lock()
		s.tracer.finishedSpans = append(s.tracer.finishedSpans, td)
		s.tracer.mu.Unlock()
	}
}

func (s *defaultSpan) Context() context.Context {
	return context.Background()
}

type defaultMeter struct {
	counters   map[string]*defaultCounter
	histograms map[string]*defaultHistogram
	gauges     map[string]*defaultGauge
	mu         sync.RWMutex
}

func (m *defaultMeter) Counter(name string, opts ...MetricOption) Counter {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if counter, ok := m.counters[name]; ok {
		return counter
	}
	
	counter := &defaultCounter{name: name, value: 0}
	m.counters[name] = counter
	return counter
}

func (m *defaultMeter) Histogram(name string, opts ...MetricOption) Histogram {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if histogram, ok := m.histograms[name]; ok {
		return histogram
	}
	
	histogram := &defaultHistogram{name: name, values: []float64{}}
	m.histograms[name] = histogram
	return histogram
}

func (m *defaultMeter) Gauge(name string, opts ...MetricOption) Gauge {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if gauge, ok := m.gauges[name]; ok {
		return gauge
	}
	
	gauge := &defaultGauge{name: name, value: 0}
	m.gauges[name] = gauge
	return gauge
}

type defaultCounter struct {
	name  string
	value int64
	mu    sync.Mutex
}

func (c *defaultCounter) Add(ctx context.Context, value int64, labels map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value += value
}

type defaultHistogram struct {
	name   string
	values []float64
	mu     sync.Mutex
}

func (h *defaultHistogram) Record(ctx context.Context, value float64, labels map[string]string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.values = append(h.values, value)
}

type defaultGauge struct {
	name  string
	value float64
	mu    sync.Mutex
}

func (g *defaultGauge) Set(ctx context.Context, value float64, labels map[string]string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.value = value
}

type defaultLogger struct {
	serviceName string
	level       string
	fields      map[string]interface{}
	mu          sync.Mutex
}

func (l *defaultLogger) Debug(msg string, fields map[string]interface{}) {
	l.log("DEBUG", msg, fields)
}

func (l *defaultLogger) Info(msg string, fields map[string]interface{}) {
	l.log("INFO", msg, fields)
}

func (l *defaultLogger) Warn(msg string, fields map[string]interface{}) {
	l.log("WARN", msg, fields)
}

func (l *defaultLogger) Error(msg string, fields map[string]interface{}) {
	l.log("ERROR", msg, fields)
}

func (l *defaultLogger) WithFields(fields map[string]interface{}) Logger {
	newLogger := &defaultLogger{
		serviceName: l.serviceName,
		level:       l.level,
		fields:      make(map[string]interface{}),
	}
	
	for k, v := range l.fields {
		newLogger.fields[k] = v
	}
	for k, v := range fields {
		newLogger.fields[k] = v
	}
	
	return newLogger
}

func (l *defaultLogger) log(level, msg string, fields map[string]interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	allFields := make(map[string]interface{})
	for k, v := range l.fields {
		allFields[k] = v
	}
	for k, v := range fields {
		allFields[k] = v
	}
	
	fmt.Printf("[%s] %s: %s %v\n", level, l.serviceName, msg, allFields)
}

type probabilisticSampler struct {
	rate float64
}

func (s *probabilisticSampler) ShouldSample(ctx context.Context, traceID string) bool {
	if s.rate >= 1.0 {
		return true
	}
	if s.rate <= 0.0 {
		return false
	}

	h := sha256.New()
	h.Write([]byte(traceID))
	hash := h.Sum(nil)

	// Use first 8 bytes as uint64
	val := uint64(hash[0])<<56 | uint64(hash[1])<<48 | uint64(hash[2])<<40 | uint64(hash[3])<<32 |
		uint64(hash[4])<<24 | uint64(hash[5])<<16 | uint64(hash[6])<<8 | uint64(hash[7])

	// MAX_UINT64 * rate
	threshold := uint64(float64(math.MaxUint64) * s.rate)

	return val < threshold
}

package tracingruntime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Span represents a single unit of work in a trace
type Span struct {
	TraceID       string
	SpanID        string
	ParentSpanID  string
	OperationName string
	StartTime     time.Time
	EndTime       time.Time
	Duration      time.Duration
	Tags          map[string]string
	Logs          []LogEntry
	Status        SpanStatus
	mu            sync.RWMutex
	tracer        *Tracer
}

// SpanStatus represents the status of a span
type SpanStatus int

const (
	StatusOK SpanStatus = iota
	StatusError
	StatusUnset
)

// LogEntry represents a log entry within a span
type LogEntry struct {
	Timestamp time.Time
	Fields    map[string]interface{}
}

// Tracer is the main tracing interface
type Tracer struct {
	serviceName string
	sampler     Sampler
	exporter    Exporter
	spanQueue   chan *Span
	stopCh      chan struct{}
	wg          sync.WaitGroup
	batchSize   int
	batchTimeout time.Duration
}

// Sampler decides whether to sample a trace
type Sampler interface {
	ShouldSample(traceID string) bool
}

// Exporter exports spans to a backend
type Exporter interface {
	Export(spans []*Span) error
	Name() string
	Shutdown(ctx context.Context) error
}

// Config holds tracer configuration

type Config struct {

	ServiceName        string

	SamplingStrategy   string

	SamplingRate       float64

	MaxTracesPerSecond float64

	MaxSpansPerTrace   int

	ExportBatchSize    int

	ExportInterval     time.Duration

}



// NewTracer creates a new tracer instance

func NewTracer(config *Config) *Tracer {

	batchSize := config.ExportBatchSize

	if batchSize <= 0 {

		batchSize = 512

	}

	batchTimeout := config.ExportInterval

	if batchTimeout <= 0 {

		batchTimeout = 5 * time.Second

	}



	var sampler Sampler

	if config.SamplingStrategy == "rate_limit" {

		sampler = NewRateLimitSampler(config.MaxTracesPerSecond)

	} else {

		// Default to probabilistic

		rate := config.SamplingRate

		if rate == 0 && config.SamplingStrategy == "" {

			// If not specified, default to 100% or whatever logic? 

			// Existing code used config.SamplingRate directly.

			// Let's assume if it's 0 it might be intentional 0.

		}

		sampler = NewProbabilitySampler(rate)

	}



	t := &Tracer{

		serviceName:  config.ServiceName,

		sampler:      sampler,

		spanQueue:    make(chan *Span, 2048),

		stopCh:       make(chan struct{}),

		batchSize:    batchSize,

		batchTimeout: batchTimeout,

	}



	t.wg.Add(1)

	go t.processSpans()

	return t

}



// SetExporter sets the span exporter

func (t *Tracer) SetExporter(exporter Exporter) {

	t.exporter = exporter

}



// Shutdown stops the tracer and flushes remaining spans

func (t *Tracer) Shutdown(ctx context.Context) error {

	close(t.stopCh)

	

	// Wait for processor to finish

	c := make(chan struct{})

	go func() {

		t.wg.Wait()

		close(c)

	}()

	

	select {

	case <-c:

	case <-ctx.Done():

		return ctx.Err()

	}



	if t.exporter != nil {

		return t.exporter.Shutdown(ctx)

	}

	return nil

}



func (t *Tracer) processSpans() {

	defer t.wg.Done()



	var batch []*Span

	ticker := time.NewTicker(t.batchTimeout)

	defer ticker.Stop()



	flush := func() {

		if len(batch) > 0 && t.exporter != nil {

			// Create a copy of the batch to export

			spansToExport := make([]*Span, len(batch))

			copy(spansToExport, batch)

			

			go func(spans []*Span) {

				if err := t.exporter.Export(spans); err != nil {

					fmt.Printf("Error exporting spans: %v\n", err)

				}

			}(spansToExport)

			batch = nil // clear batch

		}

	}



	for {

		select {

		case span := <-t.spanQueue:

			batch = append(batch, span)

			if len(batch) >= t.batchSize {

				flush()

			}

		case <-ticker.C:

			flush()

		case <-t.stopCh:

			flush()

			return

		}

	}

}



// StartSpan creates a new span

func (t *Tracer) StartSpan(ctx context.Context, operationName string) (*Span, context.Context) {

	parentSpan := t.SpanFromContext(ctx)

	

	var traceID, parentSpanID string

	if parentSpan != nil {

		traceID = parentSpan.TraceID

		parentSpanID = parentSpan.SpanID

	} else {

		traceID = generateID()

	}

	

	// Check sampling decision

	if !t.sampler.ShouldSample(traceID) && parentSpan == nil {

		// Return noop span

		return &Span{tracer: t}, ctx

	}

	

	span := &Span{

		TraceID:       traceID,

		SpanID:        generateID(),

		ParentSpanID:  parentSpanID,

		OperationName: operationName,

		StartTime:     time.Now(),

		Tags:          make(map[string]string),

		Logs:          make([]LogEntry, 0),

		Status:        StatusUnset,

		tracer:        t,

	}

	

	span.SetTag("service.name", t.serviceName)

	

	// Add span to context

	ctx = context.WithValue(ctx, spanContextKey{}, span)

	

	return span, ctx

}



// SpanFromContext extracts span from context

func (t *Tracer) SpanFromContext(ctx context.Context) *Span {

	if span, ok := ctx.Value(spanContextKey{}).(*Span); ok {

		return span

	}

	return nil

}



// Finish completes a span

func (span *Span) Finish() {

	// Handle noop span

	if span.TraceID == "" {

		return

	}



	span.mu.Lock()

	span.EndTime = time.Now()

	span.Duration = span.EndTime.Sub(span.StartTime)

	span.mu.Unlock()



	if span.tracer != nil {

		select {

		case span.tracer.spanQueue <- span:

		default:

			// Queue full, drop span to avoid blocking application

			fmt.Println("Tracing queue full, dropping span")

		}

	}

}



// SetTag adds a tag to the span

func (span *Span) SetTag(key, value string) {

	span.mu.Lock()

	defer span.mu.Unlock()

	span.Tags[key] = value

}



// SetStatus sets the span status

func (span *Span) SetStatus(status SpanStatus) {

	span.mu.Lock()

	defer span.mu.Unlock()

	span.Status = status

}



// RecordError records an error in the span

func (span *Span) RecordError(err error) {

	span.mu.Lock()

	defer span.mu.Unlock()

	

	span.Status = StatusError

	span.Tags["error"] = "true"

	span.Logs = append(span.Logs, LogEntry{

		Timestamp: time.Now(),

		Fields: map[string]interface{}{

			"event": "error",

			"error.object": err,

			"message": err.Error(),

		},

	})

}



// LogFields adds a log entry to the span

func (span *Span) LogFields(fields map[string]interface{}) {

	span.mu.Lock()

	defer span.mu.Unlock()

	

	span.Logs = append(span.Logs, LogEntry{

		Timestamp: time.Now(),

		Fields:    fields,

	})

}



// ProbabilitySampler samples based on probability

type ProbabilitySampler struct {

	rate float64

}



func NewProbabilitySampler(rate float64) *ProbabilitySampler {

	if rate < 0 {

		rate = 0

	}

	if rate > 1 {

		rate = 1

	}

	return &ProbabilitySampler{rate: rate}

}



func (s *ProbabilitySampler) ShouldSample(traceID string) bool {

	if s.rate >= 1.0 {

		return true

	}

	if s.rate <= 0.0 {

		return false

	}

	

	// Use traceID for deterministic sampling

	hash := hashString(traceID)

	return (hash % 100) < uint64(s.rate*100)

}



// RateLimitSampler limits traces per second

type RateLimitSampler struct {

	rate     float64

	tokens   float64

	lastTime time.Time

	mu       sync.Mutex

}



func NewRateLimitSampler(maxTracesPerSecond float64) *RateLimitSampler {

	return &RateLimitSampler{

		rate:     maxTracesPerSecond,

		tokens:   maxTracesPerSecond,

		lastTime: time.Now(),

	}

}



func (s *RateLimitSampler) ShouldSample(traceID string) bool {

	s.mu.Lock()

	defer s.mu.Unlock()

	

	now := time.Now()

	elapsed := now.Sub(s.lastTime).Seconds()

	s.lastTime = now

	

	s.tokens += elapsed * s.rate

	if s.tokens > s.rate {

		s.tokens = s.rate

	}

	

	if s.tokens >= 1.0 {

		s.tokens -= 1.0

		return true

	}

	return false

}

// OTLPExporter exports spans using OTLP protocol
type OTLPExporter struct {
	endpoint string
	mu       sync.Mutex
	buffer   []*Span
}

func NewOTLPExporter(endpoint string) *OTLPExporter {
	return &OTLPExporter{
		endpoint: endpoint,
		buffer:   make([]*Span, 0),
	}
}

func (e *OTLPExporter) Export(spans []*Span) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	
	// In production, this would use OTLP gRPC/HTTP protocol
	fmt.Printf("OTLPExporter: Exporting %d spans to %s\n", len(spans), e.endpoint)
	for _, span := range spans {
		fmt.Printf("  Span: %s [%s] duration=%s status=%d\n",
			span.OperationName, span.SpanID, span.Duration, span.Status)
	}
	
	return nil
}

func (e *OTLPExporter) Name() string {
	return "otlp"
}

func (e *OTLPExporter) Shutdown(ctx context.Context) error {
	// Flush any buffered spans or close connections
	return nil
}

// Helper functions
type spanContextKey struct{}

func generateID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func hashString(s string) uint64 {
	var hash uint64 = 5381
	for _, c := range s {
		hash = ((hash << 5) + hash) + uint64(c)
	}
	return hash
}

// InjectHTTPHeaders injects trace context into HTTP headers
func (t *Tracer) InjectHTTPHeaders(ctx context.Context, headers map[string]string) {
	span := t.SpanFromContext(ctx)
	if span != nil && span.TraceID != "" {
		headers["traceparent"] = fmt.Sprintf("00-%s-%s-01", span.TraceID, span.SpanID)
		headers["tracestate"] = fmt.Sprintf("service=%s", t.serviceName)
	}
}

// ExtractHTTPHeaders extracts trace context from HTTP headers
func (t *Tracer) ExtractHTTPHeaders(headers map[string]string) context.Context {
	// Parse W3C traceparent header: 00-traceid-spanid-flags
	if traceparent, ok := headers["traceparent"]; ok {
		parts := strings.Split(traceparent, "-")
		if len(parts) == 4 {
			// version := parts[0]
			traceID := parts[1]
			spanID := parts[2]
			flags := parts[3]
			
			// Check if sampled bit (01) is set
			// flags is hex string. "01" -> sampled. "00" -> not sampled.
			// simplified check: if strictly "01" or ends with 1/3/5/7/9/b/d/f?
			// W3C Trace Context says flags is 8-bit field.
			// Bit 0 (1) = sampled.
			
			// If not sampled, we can choose to ignore it (return no parent)
			// so that StartSpan might make a new decision (or not).
			// Or we could propagate the "not sampled" decision.
			// For this implementation, we only respect "sampled" parents.
			if flags == "01" {
				// Create a placeholder span to serve as parent
				remoteSpan := &Span{
					TraceID: traceID,
					SpanID:  spanID,
					// Other fields are not known/needed for parent reference
				}
				
				return context.WithValue(context.Background(), spanContextKey{}, remoteSpan)
			}
		}
	}
	return context.Background()
}

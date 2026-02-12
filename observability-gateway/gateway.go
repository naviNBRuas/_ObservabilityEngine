package observabilitygateway

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Gateway provides universal data ingestion with protocol translation
type Gateway struct {
	mu          sync.RWMutex
	config      *Config
	receivers   map[string]Receiver
	processors  []Processor
	exporters   map[string]Exporter
	buffer      chan *DataPoint
	stats       *GatewayStats
	running     bool
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

type Config struct {
	BufferSize      int
	NumWorkers      int
	EnableTenancy   bool
	EnableRateLimit bool
	EnableBuffering bool
}

type DataPoint struct {
	Protocol    string
	Tenant      string
	Type        DataType
	Timestamp   time.Time
	Data        interface{}
	Metadata    map[string]string
	Size        int64
}

type DataType string

const (
	DataTypeMetric DataType = "metric"
	DataTypeTrace  DataType = "trace"
	DataTypeLog    DataType = "log"
	DataTypeEvent  DataType = "event"
)

type Receiver interface {
	Start(ctx context.Context) error
	Stop() error
	Protocol() string
	Receive() (<-chan *DataPoint, error)
}

type Processor interface {
	Process(*DataPoint) (*DataPoint, error)
	Name() string
}

type Exporter interface {
	Export([]*DataPoint) error
	Name() string
}

type GatewayStats struct {
	ReceivedTotal    int64
	ProcessedTotal   int64
	ExportedTotal    int64
	DroppedTotal     int64
	ErrorsTotal      int64
	BytesReceived    int64
	BytesExported    int64
	LastProcessedAt  time.Time
}

// NewGateway creates a new observability gateway
func NewGateway(config *Config) *Gateway {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Gateway{
		config:     config,
		receivers:  make(map[string]Receiver),
		processors: make([]Processor, 0),
		exporters:  make(map[string]Exporter),
		buffer:     make(chan *DataPoint, config.BufferSize),
		stats:      &GatewayStats{},
		ctx:        ctx,
		cancel:     cancel,
	}
}

// RegisterReceiver adds a protocol receiver
func (g *Gateway) RegisterReceiver(receiver Receiver) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	g.receivers[receiver.Protocol()] = receiver
	return nil
}

// RegisterProcessor adds a data processor
func (g *Gateway) RegisterProcessor(processor Processor) {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	g.processors = append(g.processors, processor)
}

// RegisterExporter adds a data exporter
func (g *Gateway) RegisterExporter(name string, exporter Exporter) {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	g.exporters[name] = exporter
}

// Start begins gateway operation
func (g *Gateway) Start() error {
	g.mu.Lock()
	if g.running {
		g.mu.Unlock()
		return nil
	}
	g.running = true
	g.mu.Unlock()
	
	// Start workers
	for i := 0; i < g.config.NumWorkers; i++ {
		g.wg.Add(1)
		go g.worker()
	}

	// Start all receivers
	startedReceivers := make([]Receiver, 0, len(g.receivers))
	for _, receiver := range g.receivers {
		if err := receiver.Start(g.ctx); err != nil {
			// Rollback
			for _, r := range startedReceivers {
				r.Stop()
			}
			g.cancel() // Stop workers
			g.wg.Wait()
			g.mu.Lock()
			g.running = false
			g.mu.Unlock()
			return fmt.Errorf("failed to start receiver %s: %w", receiver.Protocol(), err)
		}
		startedReceivers = append(startedReceivers, receiver)

		dataChan, err := receiver.Receive()
		if err != nil {
			// Rollback
			for _, r := range startedReceivers {
				r.Stop()
			}
			g.cancel()
			g.wg.Wait()
			g.mu.Lock()
			g.running = false
			g.mu.Unlock()
			return fmt.Errorf("failed to get channel for receiver %s: %w", receiver.Protocol(), err)
		}
		
		go g.consumeReceiver(dataChan)
	}
	
	return nil
}

// consumeReceiver consumes data from a receiver channel
func (g *Gateway) consumeReceiver(dataChan <-chan *DataPoint) {
	for {
		select {
		case dataPoint, ok := <-dataChan:
			if !ok {
				return
			}
			g.buffer <- dataPoint
			atomic.AddInt64(&g.stats.ReceivedTotal, 1)
			atomic.AddInt64(&g.stats.BytesReceived, dataPoint.Size)
			
		case <-g.ctx.Done():
			return
		}
	}
}

// Stop halts gateway
func (g *Gateway) Stop() error {
	g.cancel()
	g.mu.Lock()
	g.running = false
	g.mu.Unlock()
	
	// Stop all receivers
	for _, receiver := range g.receivers {
		receiver.Stop()
	}
	
	g.wg.Wait()
	
	return nil
}



// worker processes data from buffer
func (g *Gateway) worker() {
	defer g.wg.Done()
	batch := make([]*DataPoint, 0, 100)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case dataPoint := <-g.buffer:
			// Process data
			processed, err := g.processData(dataPoint)
			if err != nil {
				atomic.AddInt64(&g.stats.ErrorsTotal, 1)
				continue
			}
			
			if processed != nil {
				batch = append(batch, processed)
				atomic.AddInt64(&g.stats.ProcessedTotal, 1)
			}
			
			// Flush batch when full
			if len(batch) >= 100 {
				g.exportBatch(batch)
				batch = batch[:0]
			}
			
		case <-ticker.C:
			// Periodic flush
			if len(batch) > 0 {
				g.exportBatch(batch)
				batch = batch[:0]
			}
			
		case <-g.ctx.Done():
			// Final flush
			if len(batch) > 0 {
				g.exportBatch(batch)
			}
			return
		}
	}
}

// processData applies all processors
func (g *Gateway) processData(dataPoint *DataPoint) (*DataPoint, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	processed := dataPoint
	
	for _, processor := range g.processors {
		var err error
		processed, err = processor.Process(processed)
		if err != nil {
			return nil, err
		}
		if processed == nil {
			// Processor dropped data
			atomic.AddInt64(&g.stats.DroppedTotal, 1)
			return nil, nil
		}
	}
	
	return processed, nil
}

// exportBatch exports data to all exporters
func (g *Gateway) exportBatch(batch []*DataPoint) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	for _, exporter := range g.exporters {
		if err := exporter.Export(batch); err != nil {
			atomic.AddInt64(&g.stats.ErrorsTotal, 1)
		} else {
			atomic.AddInt64(&g.stats.ExportedTotal, int64(len(batch)))
			for _, dp := range batch {
				atomic.AddInt64(&g.stats.BytesExported, dp.Size)
			}
		}
	}
	
	g.stats.LastProcessedAt = time.Now()
}

// Protocol Receivers

// OTLPReceiver receives OpenTelemetry data
type OTLPReceiver struct {
	port     int
	protocol string
	dataChan chan *DataPoint
	ctx      context.Context
}

func NewOTLPReceiver(port int) *OTLPReceiver {
	return &OTLPReceiver{
		port:     port,
		protocol: "otlp",
		dataChan: make(chan *DataPoint, 1000),
	}
}

func (r *OTLPReceiver) Start(ctx context.Context) error {
	r.ctx = ctx
	// Start OTLP gRPC server
	return nil
}

func (r *OTLPReceiver) Stop() error {
	return nil
}

func (r *OTLPReceiver) Protocol() string {
	return r.protocol
}

func (r *OTLPReceiver) Receive() (<-chan *DataPoint, error) {
	return r.dataChan, nil
}

// PrometheusReceiver receives Prometheus metrics
type PrometheusReceiver struct {
	port     int
	protocol string
	dataChan chan *DataPoint
}

func NewPrometheusReceiver(port int) *PrometheusReceiver {
	return &PrometheusReceiver{
		port:     port,
		protocol: "prometheus",
		dataChan: make(chan *DataPoint, 1000),
	}
}

func (r *PrometheusReceiver) Start(ctx context.Context) error {
	// Start Prometheus remote write endpoint
	return nil
}

func (r *PrometheusReceiver) Stop() error {
	return nil
}

func (r *PrometheusReceiver) Protocol() string {
	return r.protocol
}

func (r *PrometheusReceiver) Receive() (<-chan *DataPoint, error) {
	return r.dataChan, nil
}

// Processors

// FilterProcessor filters data based on rules
type FilterProcessor struct {
	rules []FilterRule
}

type FilterRule struct {
	Field    string
	Operator string
	Value    interface{}
}

func NewFilterProcessor(rules []FilterRule) *FilterProcessor {
	return &FilterProcessor{rules: rules}
}

func (p *FilterProcessor) Process(dataPoint *DataPoint) (*DataPoint, error) {
	// Apply filter rules
	for _, rule := range p.rules {
		if !p.evaluateRule(rule, dataPoint) {
			return nil, nil // Drop data
		}
	}
	return dataPoint, nil
}

func (p *FilterProcessor) evaluateRule(rule FilterRule, dataPoint *DataPoint) bool {
	var value string
	
	switch rule.Field {
	case "protocol":
		value = dataPoint.Protocol
	case "tenant":
		value = dataPoint.Tenant
	case "type":
		value = string(dataPoint.Type)
	default:
		return true // Unknown field, pass through
	}
	
	switch rule.Operator {
	case "eq":
		return value == rule.Value.(string)
	case "neq":
		return value != rule.Value.(string)
	default:
		return true
	}
}

func (p *FilterProcessor) Name() string {
	return "filter"
}

// EnrichmentProcessor adds metadata
type EnrichmentProcessor struct {
	enrichments map[string]string
}

func NewEnrichmentProcessor(enrichments map[string]string) *EnrichmentProcessor {
	return &EnrichmentProcessor{enrichments: enrichments}
}

func (p *EnrichmentProcessor) Process(dataPoint *DataPoint) (*DataPoint, error) {
	for key, value := range p.enrichments {
		dataPoint.Metadata[key] = value
	}
	return dataPoint, nil
}

func (p *EnrichmentProcessor) Name() string {
	return "enrichment"
}

// Exporters

// PrometheusExporter exports to Prometheus
type PrometheusExporter struct {
	endpoint string
}

func NewPrometheusExporter(endpoint string) *PrometheusExporter {
	return &PrometheusExporter{endpoint: endpoint}
}

func (e *PrometheusExporter) Export(dataPoints []*DataPoint) error {
	// Export to Prometheus via remote write
	return nil
}

func (e *PrometheusExporter) Name() string {
	return "prometheus"
}

// S3Exporter exports to S3
type S3Exporter struct {
	bucket string
	region string
}

func NewS3Exporter(bucket, region string) *S3Exporter {
	return &S3Exporter{bucket: bucket, region: region}
}

func (e *S3Exporter) Export(dataPoints []*DataPoint) error {
	// Export to S3
	return nil
}

func (e *S3Exporter) Name() string {
	return "s3"
}

// GetStats returns gateway statistics
func (g *Gateway) GetStats() *GatewayStats {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	return &GatewayStats{
		ReceivedTotal:   atomic.LoadInt64(&g.stats.ReceivedTotal),
		ProcessedTotal:  atomic.LoadInt64(&g.stats.ProcessedTotal),
		ExportedTotal:   atomic.LoadInt64(&g.stats.ExportedTotal),
		DroppedTotal:    atomic.LoadInt64(&g.stats.DroppedTotal),
		ErrorsTotal:     atomic.LoadInt64(&g.stats.ErrorsTotal),
		BytesReceived:   atomic.LoadInt64(&g.stats.BytesReceived),
		BytesExported:   atomic.LoadInt64(&g.stats.BytesExported),
		LastProcessedAt: g.stats.LastProcessedAt,
	}
}

// GetHealth returns gateway health status
func (g *Gateway) GetHealth() map[string]interface{} {
	stats := g.GetStats()
	
	health := "healthy"
	if stats.ErrorsTotal > stats.ProcessedTotal/10 {
		health = "degraded"
	}
	
	return map[string]interface{}{
		"status":          health,
		"receivers":       len(g.receivers),
		"processors":      len(g.processors),
		"exporters":       len(g.exporters),
		"buffer_usage":    fmt.Sprintf("%d/%d", len(g.buffer), cap(g.buffer)),
		"throughput_rps":  g.calculateThroughput(),
	}
}

func (g *Gateway) calculateThroughput() float64 {
	if g.stats.LastProcessedAt.IsZero() {
		return 0
	}
	
	elapsed := time.Since(g.stats.LastProcessedAt).Seconds()
	if elapsed > 0 {
		return float64(g.stats.ProcessedTotal) / elapsed
	}
	return 0
}

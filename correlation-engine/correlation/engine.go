package correlation

import (
	"fmt"
	"sync"
	"time"
)

// Logger defines a simple logging interface
type Logger interface {
	Info(msg string, keysAndValues ...interface{})
	Error(msg string, keysAndValues ...interface{})
	Debug(msg string, keysAndValues ...interface{})
}

// NoOpLogger is a default logger that does nothing
type NoOpLogger struct{}
func (l *NoOpLogger) Info(msg string, keysAndValues ...interface{}) {}
func (l *NoOpLogger) Error(msg string, keysAndValues ...interface{}) {}
func (l *NoOpLogger) Debug(msg string, keysAndValues ...interface{}) {}

// CorrelationEngine provides advanced signal correlation and RCA
type CorrelationEngine struct {
	config                 Config
	logger                 Logger
	signals                map[string]*Signal
	correlations           []*CorrelationResult
	dependencies           map[string]*ServiceDependency
	rootCauses             []*RootCauseAnalysis
	causalityGraph         *CausalityGraph
	timeSeriesDB           *TimeSeriesDatabase
	frequentistAnalyzer    *FrequentistAnalyzer
	bayesianAnalyzer       *BayesianAnalyzer
	graphAnalyzer          *GraphAnalyzer
	textAnalyzer           *TextAnalyzer
	anomalyCorrelator      *AnomalyCorrelator
	eventStreamProcessor   *EventStreamProcessor
	feedbackLoop           *FeedbackLoop
	correlationStats       *CorrelationStatistics
	mu                     sync.RWMutex
}

// Config configures the advanced correlation engine
type Config struct {
	Logger                     Logger
	EnableAutoCorrelation      bool
	EnableDependencyTracking   bool
	EnableRootCauseAnalysis    bool
	EnableCausalInference      bool
	EnableBayesianAnalysis     bool
	EnableGraphAnalysis        bool
	EnableTextAnalysis         bool
	EnableEventStreaming       bool
	EnableFeedbackLearning     bool
	CorrelationThreshold       float64
	TimeWindowSize             time.Duration
	MaxSignalsToCorrelate      int
	MaxDependencyDepth         int
	CausalityMethod            string // "pc", "fci", "gES", "lingam"
	IdentificationStrategy     string // "backdoor", "frontdoor", "instrumental", "doCalculus"
	InferencePower             float64
	AlphaLevel                 float64 // Significance level
	MinSampleSize              int
	BootstrapSamples           int
	MCMCIterations             int
	BayesFactor                float64
	TextAnalysisModel          string
	EventAggregationWindow     time.Duration
	EventStreamBufferSize      int
	FeedbackLearningEnabled    bool
	OnlineLearningRate         float64
}

// NewCorrelationEngine creates a new correlation engine
func NewCorrelationEngine(config Config) *CorrelationEngine {
	if config.CorrelationThreshold == 0 {
		config.CorrelationThreshold = 0.7
	}
	
	if config.TimeWindowSize == 0 {
		config.TimeWindowSize = 5 * time.Minute
	}
	
	if config.MaxSignalsToCorrelate == 0 {
		config.MaxSignalsToCorrelate = 100
	}
	
	if config.MaxDependencyDepth == 0 {
		config.MaxDependencyDepth = 5
	}

	logger := config.Logger
	if logger == nil {
		logger = &NoOpLogger{}
	}
	
	return &CorrelationEngine{
		config:       config,
		logger:       logger,
		signals:      make(map[string]*Signal),
		correlations: []*CorrelationResult{},
		dependencies: make(map[string]*ServiceDependency),
		rootCauses:   []*RootCauseAnalysis{},
		frequentistAnalyzer: &FrequentistAnalyzer{
			hypothesisTests:     make(map[string]*HypothesisTest),
			effectSizes:         make(map[string]float64),
			confidenceIntervals: make(map[string][2]float64),
		},
		graphAnalyzer: &GraphAnalyzer{
			centralityScores: make(map[string]float64),
		},
		textAnalyzer: &TextAnalyzer{
			entities: make(map[string]*Entity),
		},
		anomalyCorrelator: &AnomalyCorrelator{
			anomalies:       []AnomalyEvent{},
			anomalyPatterns: make(map[string]*AnomalyPattern),
		},
	}
}

// AddSignal adds a signal for correlation analysis
func (ce *CorrelationEngine) AddSignal(signal *Signal) error {
	ce.mu.Lock()
	defer ce.mu.Unlock()
	
	if signal == nil {
		return fmt.Errorf("signal cannot be nil")
	}
	if signal.ID == "" {
		return fmt.Errorf("signal ID cannot be empty")
	}

	ce.signals[signal.ID] = signal
	ce.logger.Debug("Added signal", "id", signal.ID, "name", signal.Name)
	
	// If anomaly correlator is initialized, check for anomalies immediately
	if ce.anomalyCorrelator != nil && signal.Confidence > 0.9 && signal.Value > 90 { 
		// Simple threshold for demo
		event := AnomalyEvent{
			ID: "anom_" + signal.ID,
			Timestamp: signal.Timestamp,
			Signal: signal,
			Severity: "high",
			Deviation: signal.Value,
		}
		ce.anomalyCorrelator.RecordAnomaly(event)
		ce.logger.Info("Anomaly recorded", "id", event.ID, "signal", signal.ID)
	}
	return nil
}

// CorrelateSignals finds correlations between signals
func (ce *CorrelationEngine) CorrelateSignals(signalIDs []string) ([]*CorrelationResult, error) {
	ce.mu.RLock()
	defer ce.mu.RUnlock()
	
	correlations := []*CorrelationResult{}
	
	// Limit number of signals to analyze
	if len(signalIDs) > ce.config.MaxSignalsToCorrelate {
		ce.logger.Info("Limiting signals for correlation", "requested", len(signalIDs), "limit", ce.config.MaxSignalsToCorrelate)
		signalIDs = signalIDs[:ce.config.MaxSignalsToCorrelate]
	}
	
	// Correlate all pairs of signals
	for i := 0; i < len(signalIDs); i++ {
		for j := i + 1; j < len(signalIDs); j++ {
			signalA, okA := ce.signals[signalIDs[i]]
			signalB, okB := ce.signals[signalIDs[j]]
			
			if !okA || !okB || signalA == nil || signalB == nil {
				ce.logger.Debug("Signal not found or nil", "idA", signalIDs[i], "idB", signalIDs[j])
				continue
			}
			
			// Check if signals are within time window
			timeDiff := signalA.Timestamp.Sub(signalB.Timestamp)
			if timeDiff < 0 {
				timeDiff = -timeDiff
			}
			
			if timeDiff > ce.config.TimeWindowSize {
				continue
			}
			
			// Calculate correlation
			result := ce.calculateCorrelation(signalA, signalB)
			
			if result.CorrelationScore >= ce.config.CorrelationThreshold {
				correlations = append(correlations, result)
			}
		}
	}
	
	return correlations, nil
}

// AddServiceDependency records a service dependency
func (ce *CorrelationEngine) AddServiceDependency(dep *ServiceDependency) error {
	ce.mu.Lock()
	defer ce.mu.Unlock()
	
	if dep == nil {
		return fmt.Errorf("dependency cannot be nil")
	}
	if dep.Source == "" || dep.Destination == "" {
		return fmt.Errorf("dependency source and destination must be set")
	}

	key := fmt.Sprintf("%s-%s", dep.Source, dep.Destination)
	ce.dependencies[key] = dep
	ce.logger.Debug("Added dependency", "source", dep.Source, "destination", dep.Destination)
	return nil
}

// GetDependencyGraph returns the current dependency graph
func (ce *CorrelationEngine) GetDependencyGraph() *DependencyGraph {
	ce.mu.RLock()
	defer ce.mu.RUnlock()
	
	graph := &DependencyGraph{
		Nodes:     []string{},
		Edges:     []*ServiceDependency{},
		Adjacency: make(map[string][]string),
	}
	
	// Track unique nodes
	nodeMap := make(map[string]bool)

	// Build graph from dependencies
	for _, dep := range ce.dependencies {
		graph.Edges = append(graph.Edges, dep)
		
		if !nodeMap[dep.Source] {
			nodeMap[dep.Source] = true
			graph.Nodes = append(graph.Nodes, dep.Source)
		}
		if !nodeMap[dep.Destination] {
			nodeMap[dep.Destination] = true
			graph.Nodes = append(graph.Nodes, dep.Destination)
		}
		
		graph.Adjacency[dep.Source] = append(graph.Adjacency[dep.Source], dep.Destination)
	}
	
	// Find critical path (simplified)
	graph.CriticalPath = ce.findCriticalPath(graph)
	
	return graph
}

// findCriticalPath finds the longest path in the dependency graph
func (ce *CorrelationEngine) findCriticalPath(graph *DependencyGraph) []string {
	path := []string{}
	
	// Find service with no incoming edges as starting point (roots)
	inbound := make(map[string]int)
	
	// Initialize counts for all known nodes
	nodes := make(map[string]bool)
	for src, deps := range graph.Adjacency {
		nodes[src] = true
		for _, dest := range deps {
			nodes[dest] = true
			inbound[dest]++
		}
	}
	
	for node := range nodes {
		if _, exists := inbound[node]; !exists {
			inbound[node] = 0
		}
	}
	
	var roots []string
	for service, count := range inbound {
		if count == 0 {
			roots = append(roots, service)
		}
	}
	
	// DFS to find longest path from any root
	longest := []string{}
	for _, root := range roots {
		visited := make(map[string]bool)
		p := ce.dfsLongestPath(graph, root, visited)
		if len(p) > len(longest) {
			longest = p
		}
	}
	path = longest
	
	return path
}

// dfsLongestPath finds the longest path using DFS
func (ce *CorrelationEngine) dfsLongestPath(graph *DependencyGraph, node string, visited map[string]bool) []string {
	visited[node] = true
	defer func() { visited[node] = false }()
	
	longestPath := []string{node}
	
	if neighbors, ok := graph.Adjacency[node]; ok {
		for _, neighbor := range neighbors {
			// Avoid cycles
			if !visited[neighbor] {
				path := ce.dfsLongestPath(graph, neighbor, visited)
				currentPath := append([]string{node}, path...)
				if len(currentPath) > len(longestPath) {
					longestPath = currentPath
				}
			}
		}
	}
	
	return longestPath
}

// AnalyzeRootCause performs root cause analysis
func (ce *CorrelationEngine) AnalyzeRootCause(incidentID, incidentType string, signals []*Signal) *RootCauseAnalysis {
	ce.mu.Lock()
	defer ce.mu.Unlock()
	
	ce.logger.Info("Starting Root Cause Analysis", "incidentID", incidentID, "signalCount", len(signals))

	analysis := &RootCauseAnalysis{
		ID:             generateAnalysisID(),
		Timestamp:      time.Now(),
		IncidentID:     incidentID,
		IncidentType:   incidentType,
		RootCauses:     []*RootCause{},
		AffectedServices: []string{},
		ImpactedMetrics: []string{},
		OverallConfidence:     0.0,
	}
	
	// Correlate signals to find patterns
	for i, signal := range signals {
		analysis.AffectedServices = appendUnique(analysis.AffectedServices, signal.Source)
		analysis.ImpactedMetrics = appendUnique(analysis.ImpactedMetrics, signal.Name)
		
		// Find correlated signals
		for j := i + 1; j < len(signals); j++ {
			corr := ce.calculateCorrelation(signal, signals[j])
			
			if corr.CorrelationScore > 0.5 {
				rootCause := &RootCause{
					Name:        fmt.Sprintf("Correlation between %s and %s", signal.Name, signals[j].Name),
					Description: corr.Explanation,
					Probability: corr.Confidence,
					EvidenceString:    []string{fmt.Sprintf("Signal: %s", signal.ID), fmt.Sprintf("Signal: %s", signals[j].ID)},
					Signals:     []*Signal{signal, signals[j]},
				}
				
				analysis.RootCauses = append(analysis.RootCauses, rootCause)
			}
		}
	}
	
	// Calculate confidence
	if len(analysis.RootCauses) > 0 {
		totalProb := 0.0
		for _, rc := range analysis.RootCauses {
			totalProb += rc.Probability
		}
		analysis.OverallConfidence = totalProb / float64(len(analysis.RootCauses))
	}
	
	ce.rootCauses = append(ce.rootCauses, analysis)
	ce.logger.Info("Completed Root Cause Analysis", "incidentID", incidentID, "confidence", analysis.OverallConfidence)
	return analysis
}

// GetServiceHealth returns the health of all services
func (ce *CorrelationEngine) GetServiceHealth() map[string]map[string]interface{} {
	ce.mu.RLock()
	defer ce.mu.RUnlock()
	
	health := make(map[string]map[string]interface{})
	
	for _, dep := range ce.dependencies {
		source := dep.Source
		if _, ok := health[source]; !ok {
			health[source] = make(map[string]interface{})
		}
		
		health[source][dep.Destination] = map[string]interface{}{
			"type":        dep.Type,
			"healthy":     dep.IsHealthy,
			"error_rate":  dep.ErrorRate,
			"latency_ms":  dep.AvgLatency.Milliseconds(),
			"throughput":  dep.Throughput,
			"critical":    dep.CriticalPath,
		}
	}
	
	return health
}

func (ce *CorrelationEngine) calculateCorrelation(signalA, signalB *Signal) *CorrelationResult {
	result := &CorrelationResult{
		SignalA: signalA,
		SignalB: signalB,
		CorrelationType: "no-correlation",
		CorrelationScore: 0.0,
		Confidence: 0.0,
	}
	
	score := 0.0
	explanation := ""
	
	// 1. Temporal Proximity (already checked by caller, but we score it)
	timeDiff := signalA.Timestamp.Sub(signalB.Timestamp)
	if timeDiff < 0 {
		timeDiff = -timeDiff
	}
	
	// Score decreases as time difference increases
	if ce.config.TimeWindowSize > 0 {
		temporalScore := 1.0 - (float64(timeDiff) / float64(ce.config.TimeWindowSize))
		if temporalScore < 0 {
			temporalScore = 0
		}
		score += temporalScore * 0.4 // 40% weight
		if temporalScore > 0.8 {
			explanation += "Events occurred very close in time. "
		}
	}
	
	// 2. Metadata/Tag Overlap
	tagMatches := 0
	for k, v := range signalA.Tags {
		if val, ok := signalB.Tags[k]; ok && val == v {
			tagMatches++
		}
	}
	// Check common fields
	if signalA.Service == signalB.Service && signalA.Service != "" {
		tagMatches++
		explanation += fmt.Sprintf("Both affect service %s. ", signalA.Service)
	}
	if signalA.Source == signalB.Source && signalA.Source != "" {
		tagMatches++
		explanation += fmt.Sprintf("Both from source %s. ", signalA.Source)
	}
	
	// Max 3 tag matches for full score (0.3)
	tagScore := float64(tagMatches) * 0.1
	if tagScore > 0.3 {
		tagScore = 0.3
	}
	score += tagScore
	
	// 3. Dependency Check
	depKey1 := fmt.Sprintf("%s-%s", signalA.Service, signalB.Service)
	depKey2 := fmt.Sprintf("%s-%s", signalB.Service, signalA.Service)
	
	if _, ok := ce.dependencies[depKey1]; ok {
		score += 0.3
		explanation += fmt.Sprintf("Dependency exists: %s -> %s. ", signalA.Service, signalB.Service)
		result.CausalDirection = "A->B"
	} else if _, ok := ce.dependencies[depKey2]; ok {
		score += 0.3
		explanation += fmt.Sprintf("Dependency exists: %s -> %s. ", signalB.Service, signalA.Service)
		result.CausalDirection = "B->A"
	}
	
	// Finalize
	result.CorrelationScore = score
	result.Confidence = score // Simplified confidence
	if score > 0.6 {
		result.CorrelationType = "positive" // Inferred relationship
	}
	
	if explanation == "" {
		explanation = "Low correlation detected."
	}
	result.Explanation = explanation
	result.TimeOffset = signalA.Timestamp.Sub(signalB.Timestamp)
	
	return result
}
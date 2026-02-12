package correlation

import (
	"sort"
	"sync"
	"time"
)

// AnomalyCorrelator finds correlations in anomalies
type AnomalyCorrelator struct {
	engine          *CorrelationEngine
	anomalyPatterns map[string]*AnomalyPattern
	patterns        []*AnomalyPattern
	anomalies       []AnomalyEvent
	detectionRate   float64
	mu              sync.RWMutex
}

// AnomalyPattern represents a recurring anomaly pattern
type AnomalyPattern struct {
	ID           string
	Signals      []string
	Frequency    int
	LastOccurrence time.Time
	Duration     time.Duration
	RootCause    string
	Resolution   string
	Confidence   float64
}

// AnomalyEvent represents a detected anomaly
type AnomalyEvent struct {
	ID        string
	Timestamp time.Time
	Signal    *Signal
	Severity  string // "low", "medium", "high", "critical"
	Deviation float64
}

// NewAnomalyCorrelator creates a new anomaly correlator
func NewAnomalyCorrelator(engine *CorrelationEngine) *AnomalyCorrelator {
	return &AnomalyCorrelator{
		engine:    engine,
		anomalies: []AnomalyEvent{},
		anomalyPatterns: make(map[string]*AnomalyPattern),
	}
}

// RecordAnomaly records an anomalous signal
func (ac *AnomalyCorrelator) RecordAnomaly(event AnomalyEvent) {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	ac.anomalies = append(ac.anomalies, event)
}

// FindCorrelatedAnomalies finds anomalies that occur together
func (ac *AnomalyCorrelator) FindCorrelatedAnomalies() [][]AnomalyEvent {
	ac.mu.RLock()
	defer ac.mu.RUnlock()
	
	correlatedGroups := [][]AnomalyEvent{}
	
	// Sort anomalies by timestamp
	anomalies := make([]AnomalyEvent, len(ac.anomalies))
	copy(anomalies, ac.anomalies)
	sort.Slice(anomalies, func(i, j int) bool {
		return anomalies[i].Timestamp.Before(anomalies[j].Timestamp)
	})
	
	// Group anomalies that occur within 1 minute of each other
	for i := 0; i < len(anomalies); i++ {
		// Check if this anomaly is already part of a group (optimization omitted for simplicity)
		
		group := []AnomalyEvent{anomalies[i]}
		
		for j := i + 1; j < len(anomalies); j++ {
			if anomalies[j].Timestamp.Sub(anomalies[i].Timestamp) <= time.Minute {
				group = append(group, anomalies[j])
			} else {
				// Since it's sorted, we can break early
				break
			}
		}
		
		if len(group) > 1 {
			correlatedGroups = append(correlatedGroups, group)
		}
	}
	
	return correlatedGroups
}

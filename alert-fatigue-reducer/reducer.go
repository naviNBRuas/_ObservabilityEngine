package reducer

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics
var (
	alertsReceived = promauto.NewCounter(prometheus.CounterOpts{
		Name: "alert_fatigue_reducer_alerts_received_total",
		Help: "The total number of alerts received",
	})
	alertsProcessed = promauto.NewCounter(prometheus.CounterOpts{
		Name: "alert_fatigue_reducer_alerts_processed_total",
		Help: "The total number of alerts processed (not dropped)",
	})
	alertsSuppressed = promauto.NewCounter(prometheus.CounterOpts{
		Name: "alert_fatigue_reducer_alerts_suppressed_total",
		Help: "The total number of alerts suppressed/deduplicated",
	})
)

type Alert struct {
	ID          string
	Name        string
	Source      string
	Severity    string
	Message     string
	Labels      map[string]string
	Timestamp   time.Time
	Fingerprint string
	GroupID     string
	IsDuplicate bool
	Destination string
	Priority    int
}

type AlertFatigueReducer struct {
	mu                  sync.RWMutex
	config              Config
	alertGroups         map[string]*AlertGroup
	silencedAlerts      map[string]time.Time
	dedupeWindow        time.Duration
	correlationRules    []CorrelationRule
	router              *Router
	priorityScorer      *PriorityScorer
}

type AlertGroup struct {
	ID         string
	Alerts     []*Alert
	FirstSeen  time.Time
	LastSeen   time.Time
	Count      int
	Suppressed bool
}

type CorrelationRule struct {
	Name       string
	Patterns   []string
	TimeWindow time.Duration
}

func NewAlertFatigueReducer(config Config) *AlertFatigueReducer {
	dedupeWindow := config.Deduplication.Window
	if dedupeWindow == 0 {
		// Default to 5m if not set, or if 0 means disabled, we handle that in logic
		dedupeWindow = 5 * time.Minute
	}

	return &AlertFatigueReducer{
		config:           config,
		alertGroups:      make(map[string]*AlertGroup),
		silencedAlerts:   make(map[string]time.Time),
		dedupeWindow:     dedupeWindow,
		correlationRules: make([]CorrelationRule, 0),
		router:           NewRouter(config.Routing),
		priorityScorer:   NewPriorityScorer(config.Priority),
	}
}

func (r *AlertFatigueReducer) ProcessAlert(alert *Alert) *Alert {
	alertsReceived.Inc()
	r.mu.Lock()
	defer r.mu.Unlock()

	alert.Fingerprint = r.generateFingerprint(alert)

	// Check if silenced
	if r.isSilenced(alert) {
		alert.IsDuplicate = true // Treat silenced as duplicate/suppressed
		alertsSuppressed.Inc()
		return alert
	}

	// Check for duplicates
	if r.isDuplicate(alert) {
		alert.IsDuplicate = true
		alertsSuppressed.Inc()
		return alert
	}

	// Find correlation group
	groupID := r.findCorrelationGroup(alert)
	alert.GroupID = groupID

	// Add to group
	group, exists := r.alertGroups[groupID]
	if !exists {
		group = &AlertGroup{
			ID:        groupID,
			Alerts:    make([]*Alert, 0),
			FirstSeen: alert.Timestamp,
		}
		r.alertGroups[groupID] = group
	}

	group.Alerts = append(group.Alerts, alert)
	group.LastSeen = alert.Timestamp
	group.Count++

	// Suppress if group is too large
	maxGroupSize := r.config.Correlation.MaxGroupSize
	if maxGroupSize == 0 {
		maxGroupSize = 10 // Default
	}
	
	if group.Count > maxGroupSize {
		group.Suppressed = true
		alert.IsDuplicate = true
		alertsSuppressed.Inc()
		return alert
	}

	// Calculate Priority
	alert.Priority = r.priorityScorer.Score(alert)
	
	// Route (can be called here or explicitly by caller, but calling here populates Destination)
	if r.config.Routing.DefaultDestination != "" || len(r.config.Routing.Rules) > 0 {
		alert.Destination = r.router.Route(alert)
	}

	alertsProcessed.Inc()
	return alert
}

func (r *AlertFatigueReducer) RouteAlert(alert *Alert) string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	dest := r.router.Route(alert)
	alert.Destination = dest
	return dest
}

func (r *AlertFatigueReducer) generateFingerprint(alert *Alert) string {
	// Use configured fields if available
	if len(r.config.Deduplication.FingerprintFields) > 0 {
		data := ""
		for _, field := range r.config.Deduplication.FingerprintFields {
			switch field {
			case "alertname":
				data += alert.Name
			case "service":
				data += alert.Labels["service"]
			case "severity":
				data += alert.Severity
			case "instance":
				data += alert.Labels["instance"]
			default:
				data += alert.Labels[field]
			}
			data += ":"
		}
		hash := md5.Sum([]byte(data))
		return hex.EncodeToString(hash[:])
	}
	
	data := fmt.Sprintf("%s:%s:%s:%v", alert.Name, alert.Source, alert.Severity, alert.Labels)
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (r *AlertFatigueReducer) isDuplicate(alert *Alert) bool {
	if !r.config.Deduplication.Enabled {
		return false
	}
	
	cutoff := alert.Timestamp.Add(-r.dedupeWindow)
	for _, group := range r.alertGroups {
		for _, existing := range group.Alerts {
			if existing.Fingerprint == alert.Fingerprint &&
				existing.Timestamp.After(cutoff) {
				return true
			}
		}
	}
	return false
}

func (r *AlertFatigueReducer) isSilenced(alert *Alert) bool {
	expiry, exists := r.silencedAlerts[alert.Name]
	if !exists {
		return false
	}
	if time.Now().After(expiry) {
		delete(r.silencedAlerts, alert.Name)
		return false
	}
	return true
}

func (r *AlertFatigueReducer) SilenceAlert(alertName string, duration time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.silencedAlerts[alertName] = time.Now().Add(duration)
	return nil
}

func (r *AlertFatigueReducer) findCorrelationGroup(alert *Alert) string {
	for _, group := range r.alertGroups {
		if len(group.Alerts) > 0 && r.areCorrelated(alert, group.Alerts[0]) {
			return group.ID
		}
	}
	return alert.Fingerprint[:8]
}

func (r *AlertFatigueReducer) areCorrelated(a1, a2 *Alert) bool {
	// Simple correlation logic: same severity and at least one matching label
	if a1.Severity == a2.Severity {
		for k, v := range a1.Labels {
			if a2.Labels[k] == v {
				return true
			}
		}
	}
	return false
}

func (r *AlertFatigueReducer) GetStats() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	totalAlerts := 0
	suppressedAlerts := 0
	for _, group := range r.alertGroups {
		totalAlerts += group.Count
		if group.Suppressed {
			suppressedAlerts += group.Count
		}
	}

	reduction := 0.0
	if totalAlerts > 0 {
		reduction = float64(suppressedAlerts) / float64(totalAlerts) * 100
	}

	return map[string]interface{}{
		"total_alerts":      totalAlerts,
		"active_groups":     len(r.alertGroups),
		"suppressed_alerts": suppressedAlerts,
		"noise_reduction":   reduction,
	}
}

func (r *AlertFatigueReducer) GetAlertGroups() map[string]*AlertGroup {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	groups := make(map[string]*AlertGroup)
	for k, v := range r.alertGroups {
		groups[k] = v
	}
	return groups
}

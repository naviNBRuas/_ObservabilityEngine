package cardinality

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// Controller manages metric cardinality
type Controller struct {
	mu      sync.RWMutex
	metrics map[string]*MetricInfo
	config  *Config
	stats   *Stats
}

// NewController creates a new cardinality controller
func NewController(config *Config) *Controller {
	if config == nil {
		config = DefaultConfig()
	}
	
c := &Controller{
		metrics: make(map[string]*MetricInfo),
		config:  config,
		stats:   &Stats{},
	}
	
	if c.config.Controller.Enabled {
		go c.monitor()
	}
	
	return c
}

// Track tracks a metric and its labels
func (c *Controller) Track(metricName string, labels map[string]string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	info, exists := c.metrics[metricName]
	if !exists {
		info = &MetricInfo{
			Name:     metricName,
			Labels:   make(map[string][]string),
			LastSeen: time.Now(),
		}
		c.metrics[metricName] = info
	}
	
	// Track label values
	for labelKey, labelValue := range labels {
		if contains(info.DroppedLabels, labelKey) {
			continue
		}
		if !contains(info.Labels[labelKey], labelValue) {
			info.Labels[labelKey] = append(info.Labels[labelKey], labelValue)
		}
	}
	
	// Calculate cardinality
	cardinality := 1
	for _, values := range info.Labels {
		cardinality *= len(values)
	}
	
	if info.OriginalCard == 0 {
		info.OriginalCard = cardinality
	}
	
	info.Cardinality = cardinality
	info.LastSeen = time.Now()
	
	// Check per-metric limit if defined
	if c.config.Policies.PerMetricLimit > 0 {
		if cardinality > c.config.Policies.PerMetricLimit {
			if c.config.Mitigation.AutoMitigation {
				c.applyMitigation(info)
			}
			return false
		}
	}
	
	return true
}

// AddMetricRule adds a metric mitigation rule
func (c *Controller) AddMetricRule(rule MetricRule) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.config.Mitigation.MetricRules = append(c.config.Mitigation.MetricRules, rule)
}

// GetStats returns current statistics
func (c *Controller) GetStats() *Stats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	stats := &Stats{
		TotalMetrics:  len(c.metrics),
		LastCheckTime: c.stats.LastCheckTime,
	}
	
	totalOriginal := 0
	totalCurrent := 0
	
	for _, info := range c.metrics {
		if info.OriginalCard > 0 {
			totalOriginal += info.OriginalCard
		}
		totalCurrent += info.Cardinality
	}
	
	stats.TotalCardinality = totalCurrent
	stats.PrunedCardinality = totalOriginal - totalCurrent
	
	if totalOriginal > 0 {
		stats.CostReduction = float64(stats.PrunedCardinality) / float64(totalOriginal) * 100
	}
	
	return stats
}

// GetMetricInfo returns information about a specific metric
func (c *Controller) GetMetricInfo(metricName string) (*MetricInfo, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	info, exists := c.metrics[metricName]
	return info, exists
}

// ListHighCardinalityMetrics returns metrics exceeding threshold
func (c *Controller) ListHighCardinalityMetrics(threshold int) []*MetricInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	result := make([]*MetricInfo, 0)
	for _, info := range c.metrics {
		if info.Cardinality > threshold {
			result = append(result, info)
		}
	}
	
	return result
}

// monitor periodically checks cardinality
func (c *Controller) monitor() {
	ticker := time.NewTicker(c.config.Controller.CheckInterval)
	defer ticker.Stop()
	
	for range ticker.C {
		c.checkCardinality()
	}
}

// checkCardinality performs periodic cardinality checks
func (c *Controller) checkCardinality() {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.stats.LastCheckTime = time.Now()
	
	limit := c.config.Policies.PerMetricLimit
	
	// Check for metrics exceeding thresholds
	for _, info := range c.metrics {
		if limit > 0 && info.Cardinality > limit {
			if c.config.Mitigation.AutoMitigation && !info.PruningApplied {
				c.applyMitigation(info)
			}
		}
	}
	
	retention := c.config.Tracking.Window
	if retention == 0 {
		retention = 1 * time.Hour
	}

	cutoff := time.Now().Add(-retention)
	for name, info := range c.metrics {
		if info.LastSeen.Before(cutoff) {
			delete(c.metrics, name)
		}
	}
}

// GenerateReport generates a cardinality report
func (c *Controller) GenerateReport() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	stats := c.GetStats()
	
	report := fmt.Sprintf("Cardinality Controller Report\n")
	report += fmt.Sprintf("==============================\n")
	report += fmt.Sprintf("Total Metrics: %d\n", stats.TotalMetrics)
	report += fmt.Sprintf("Total Cardinality: %d\n", stats.TotalCardinality)
	report += fmt.Sprintf("Pruned Cardinality: %d\n", stats.PrunedCardinality)
	report += fmt.Sprintf("Cost Reduction: %.2f%%\n", stats.CostReduction)
	report += fmt.Sprintf("\nTop 10 High Cardinality Metrics:\n")
	
	// Get sorted metrics by cardinality
	highCard := c.ListHighCardinalityMetrics(0)
	sort.Slice(highCard, func(i, j int) bool {
		return highCard[i].Cardinality > highCard[j].Cardinality
	})

	for i, info := range highCard {
		if i >= 10 {
			break
		}
		report += fmt.Sprintf("  %s: %d", info.Name, info.Cardinality)
		if info.PruningApplied {
			report += fmt.Sprintf(" (pruned from %d)", info.OriginalCard)
		}
		report += "\n"
	}
	
	return report
}

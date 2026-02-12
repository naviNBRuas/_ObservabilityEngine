package slocalculator

import (
	"fmt"
	"sync"
	"time"
)

// SLOType defines the type of Service Level Objective
type SLOType string

const (
	// AvailabilitySLO measures uptime/success rate
	AvailabilitySLO SLOType = "availability"
	// LatencySLO measures request duration against a threshold
	LatencySLO SLOType = "latency"
)

// SLOConfig holds configuration for creating a new SLO
type SLOConfig struct {
	Name             string
	Type             SLOType
	Target           float64 // e.g., 99.9 for 99.9%
	Window           time.Duration
	LatencyThreshold time.Duration // Only for LatencySLO
}

type SLO struct {
	Name             string
	Type             SLOType
	Target           float64
	Window           time.Duration
	LatencyThreshold time.Duration
	ErrorBudget      float64
	BudgetRemaining  float64
	CurrentAvailability float64
	BurnRate         float64
	Status           string
}

type SLI struct {
	Timestamp time.Time
	Success   bool          // For Availability
	Latency   time.Duration // For Latency
}

type Calculator struct {
	mu   sync.RWMutex
	slos map[string]*SLO
	slis map[string][]*SLI
}

func NewCalculator() *Calculator {
	return &Calculator{
		slos: make(map[string]*SLO),
		slis: make(map[string][]*SLI),
	}
}

// DefineSLO adds a new SLO to the calculator
func (c *Calculator) DefineSLO(config SLOConfig) {
	c.mu.Lock()
	defer c.mu.Unlock()

	errorBudget := (100.0 - config.Target) / 100.0

	c.slos[config.Name] = &SLO{
		Name:             config.Name,
		Type:             config.Type,
		Target:           config.Target,
		Window:           config.Window,
		LatencyThreshold: config.LatencyThreshold,
		ErrorBudget:      errorBudget,
		BudgetRemaining:  errorBudget,
		Status:           "healthy",
	}
	// Initialize empty slice if not exists
	if _, ok := c.slis[config.Name]; !ok {
		c.slis[config.Name] = make([]*SLI, 0)
	}
}

// RecordSLI adds a new SLI measurement and updates the SLO status
func (c *Calculator) RecordSLI(sloName string, sli *SLI) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	slo, exists := c.slos[sloName]
	if !exists {
		return fmt.Errorf("SLO %s not defined", sloName)
	}

	c.slis[sloName] = append(c.slis[sloName], sli)

	// Prune old SLIs
	// Optimization: In high-throughput, we might want to do this less frequently
	cutoff := time.Now().Add(-slo.Window)
	
	// Find the index of the first valid entry
	validStart := 0
	for i, s := range c.slis[sloName] {
		if s.Timestamp.After(cutoff) {
			validStart = i
			break
		}
	}
	
	// If we need to trim
	if validStart > 0 {
		// Create a new slice to release memory of underlying array if it grows too large
		// Or just reslice if we want to be fast.
		// For long running services, we want to release memory, so copy is better.
		newSlis := make([]*SLI, len(c.slis[sloName])-validStart)
		copy(newSlis, c.slis[sloName][validStart:])
		c.slis[sloName] = newSlis
	}

	// Recalculate SLO metrics
	c.calculateSLOInternal(slo)

	return nil
}

// calculateSLOInternal expects the lock to be held
func (c *Calculator) calculateSLOInternal(slo *SLO) {
	slis := c.slis[slo.Name]

	if len(slis) == 0 {
		return
	}

	successCount := 0
	for _, sli := range slis {
		isSuccess := false
		if slo.Type == AvailabilitySLO {
			isSuccess = sli.Success
		} else if slo.Type == LatencySLO {
			isSuccess = sli.Latency <= slo.LatencyThreshold
		}
		
		if isSuccess {
			successCount++
		}
	}

	availability := float64(successCount) / float64(len(slis))
	// availability is 0.0 to 1.0 here
	
	// target is typically 99.9, so let's convert availability to percentage
	availabilityPct := availability * 100.0
	slo.CurrentAvailability = availabilityPct
	
	errorRate := 1.0 - availability // ratio
	
	// Budget Remaining = Total Budget - Consumed Budget
	// But usually Budget Remaining is expressed as "how much of the error budget is left".
	// If ErrorBudget is 0.1% (0.001), and ErrorRate is 0.05% (0.0005), we have used 50% of our budget.
	// So BudgetRemaining usually means "Percentage of the Error Budget that is still available".
	// 1.0 (100%) means we haven't had any errors. 0.0 means we exhausted it.
	
	if slo.ErrorBudget > 0 {
		slo.BudgetRemaining = 1.0 - (errorRate / slo.ErrorBudget)
		// BurnRate = (Observed Error Rate) / (Allowed Error Rate)
		slo.BurnRate = errorRate / slo.ErrorBudget
	} else {
		slo.BudgetRemaining = 0
		slo.BurnRate = 0
	}

	// Update Status based on Burn Rate and Remaining Budget
	// Google SRE book recommends Burn Rate for alerting.
	// Status for dashboarding might use remaining budget.
	
	if slo.BudgetRemaining < 0 {
		slo.Status = "violated"
	} else if slo.BurnRate > 10 { // Burning 10x faster than allowed
		slo.Status = "critical"
	} else if slo.BurnRate > 2 { // Burning 2x faster than allowed
		slo.Status = "warning"
	} else {
		slo.Status = "healthy"
	}
}

func (c *Calculator) GetSLO(name string) (*SLO, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	slo, exists := c.slos[name]
	if !exists {
		return nil, fmt.Errorf("SLO %s not found", name)
	}
	// Return a copy to avoid race conditions if caller modifies it (though fields are exported)
	// For now returning pointer is standard but caller should be careful.
	return slo, nil
}

func (c *Calculator) GetAllSLOs() []*SLO {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]*SLO, 0, len(c.slos))
	for _, slo := range c.slos {
		result = append(result, slo)
	}
	return result
}

// CalculateDowntime returns the allowed downtime duration for a given window and target
func CalculateDowntime(target float64, window time.Duration) time.Duration {
	errorBudgetRatio := (100.0 - target) / 100.0
	allowedDowntime := time.Duration(float64(window) * errorBudgetRatio)
	return allowedDowntime
}

// GetBurnRateAlert checks if the SLO is consuming budget too fast
func (c *Calculator) GetBurnRateAlert(sloName string) (bool, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	slo, exists := c.slos[sloName]
	if !exists {
		return false, ""
	}

	if slo.Status == "violated" {
		return true, "VIOLATION: Error budget exhausted"
	}

	// Alert if burn rate is dangerously high
	if slo.BurnRate > 14.4 {
		// 14.4x means we burn 2% of budget in 1 hour (for 30d window) - highly critical
		return true, fmt.Sprintf("CRITICAL: Burn rate %.2fx - fast depletion", slo.BurnRate)
	} else if slo.BurnRate > 6 {
		return true, fmt.Sprintf("WARNING: Burn rate %.2fx - slow depletion", slo.BurnRate)
	}

	return false, ""
}
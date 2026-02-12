package costing

import (
	"fmt"
	"time"
)

// NewBudgetManager creates a new budget manager
func NewBudgetManager(engine *CostAttributionEngine) *BudgetManager {
	return &BudgetManager{
		budgets: make(map[string]float64),
		engine:  engine,
	}
}

// SetBudget sets budget for a service
func (bm *BudgetManager) SetBudget(serviceName string, budgetAmount float64) {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	bm.budgets[serviceName] = budgetAmount
}

// CheckBudgetAlerts checks if any services exceed budget
func (bm *BudgetManager) CheckBudgetAlerts() []BudgetAlert {
	bm.engine.mu.RLock()
	defer bm.engine.mu.RUnlock()
	
	alerts := []BudgetAlert{}
	
	bm.mu.RLock()
	defer bm.mu.RUnlock()
	
	for serviceName, budget := range bm.budgets {
		service, ok := bm.engine.services[serviceName]
		if !ok {
			continue
		}
		
		percentage := (service.TotalCost / budget) * 100
		
		if percentage >= 100 {
			alerts = append(alerts, BudgetAlert{
				ID:           fmt.Sprintf("alert_%d", time.Now().UnixNano()),
				ServiceName:  serviceName,
				BudgetLimit:  budget,
				CurrentSpend: service.TotalCost,
				Percentage:   percentage,
				Severity:     "critical",
				Timestamp:    time.Now(),
			})
		} else if percentage >= 80 {
			alerts = append(alerts, BudgetAlert{
				ID:           fmt.Sprintf("alert_%d", time.Now().UnixNano()),
				ServiceName:  serviceName,
				BudgetLimit:  budget,
				CurrentSpend: service.TotalCost,
				Percentage:   percentage,
				Severity:     "warning",
				Timestamp:    time.Now(),
			})
		}
	}
	
	return alerts
}

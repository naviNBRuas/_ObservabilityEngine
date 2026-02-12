package costing

import (
	"fmt"
	"sort"
)

// GetCostBreakdown returns detailed cost breakdown
func (cae *CostAttributionEngine) GetCostBreakdown() *CostBreakdown {
	cae.mu.RLock()
	defer cae.mu.RUnlock()
	
	breakdown := &CostBreakdown{
		Period:           cae.billingStart.Format("2006-01-02") + " to " + cae.billingEnd.Format("2006-01-02"),
		Services:         []ServiceCostSummary{},
		Trends:           make(map[string]float64),
		TopServices:      []ServiceCostSummary{},
		Recommendations:  []CostOptimization{},
	}
	
	// Calculate total cost
	totalCost := 0.0
	summaries := []ServiceCostSummary{}
	
	for name, service := range cae.services {
		summary := ServiceCostSummary{
			ServiceName:       name,
			Cost:              service.TotalCost,
			DirectCost:        service.DirectCost,
			AllocatedCost:     service.AllocatedCost,
			ResourceBreakdown: map[string]float64{
				"compute":   service.ComputeCost,
				"storage":   service.StorageCost,
				"network":   service.NetworkCost,
				"database":  service.DatabaseCost,
			},
			// Fix potential division by zero or weird trend calculation
			Trend: 0.0,
		}
		
		if service.PreviousPeriodCost > 0 {
			summary.Trend = ((service.TotalCost - service.PreviousPeriodCost) / service.PreviousPeriodCost) * 100
		}
		
		summaries = append(summaries, summary)
		totalCost += service.TotalCost
	}
	
	// Calculate percentages and sort
	if totalCost > 0 {
		for i := range summaries {
			summaries[i].Percentage = (summaries[i].Cost / totalCost) * 100
		}
	}
	
	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].Cost > summaries[j].Cost
	})
	
	breakdown.TotalCost = totalCost
	breakdown.Services = summaries
	
	// Get top 5 services
	topCount := 5
	if len(summaries) < topCount {
		topCount = len(summaries)
	}
	breakdown.TopServices = summaries[:topCount]
	
	// Generate recommendations
	breakdown.Recommendations = cae.generateRecommendations()
	
	return breakdown
}

// generateRecommendations generates cost optimization recommendations
func (cae *CostAttributionEngine) generateRecommendations() []CostOptimization {
	recommendations := []CostOptimization{}
	
	// Find services with high storage costs
	for name, service := range cae.services {
		if service.StorageCost > 0 && service.StorageCost > service.ComputeCost {
			recommendations = append(recommendations, CostOptimization{
				Title:            fmt.Sprintf("Optimize storage for %s", name),
				Description:      "Service has high storage costs compared to compute",
				PotentialSavings: service.StorageCost * 0.2,
				Priority:         "high",
				Action:           "Review and implement storage tiering",
				Impact:           "20-30% reduction in storage costs",
			})
		}
	}
	
	return recommendations
}

// NewMultiCloudCostAnalyzer creates a new multi-cloud analyzer
func NewMultiCloudCostAnalyzer(engine *CostAttributionEngine) *MultiCloudCostAnalyzer {
	return &MultiCloudCostAnalyzer{
		engine:         engine,
		cloudProviders: make(map[string]float64),
	}
}

// GetCloudDistribution returns cost distribution across clouds
func (mca *MultiCloudCostAnalyzer) GetCloudDistribution() map[string]interface{} {
	mca.engine.mu.RLock()
	defer mca.engine.mu.RUnlock()
	
	distribution := make(map[string]float64)
	
	for _, resource := range mca.engine.resources {
		distribution[resource.CloudProvider] += resource.Cost
	}
	
	return map[string]interface{}{
		"providers": distribution,
		"total":     mca.calculateTotal(distribution),
	}
}

func (mca *MultiCloudCostAnalyzer) calculateTotal(dist map[string]float64) float64 {
	total := 0.0
	for _, cost := range dist {
		total += cost
	}
	return total
}

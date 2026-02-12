package costing

import (
	"fmt"
	"time"
)

// NewCostAttributionEngine creates a new cost attribution engine
func NewCostAttributionEngine(config Config) *CostAttributionEngine {
	if config.BillingCurrency == "" {
		config.BillingCurrency = "USD"
	}
	
	if config.ComputeHourlyRate == 0 {
		config.ComputeHourlyRate = 0.05 // $0.05/CPU-hour
	}
	
	if config.StorageMonthlyRate == 0 {
		config.StorageMonthlyRate = 0.023 // $0.023/GB-month
	}
	
	if config.NetworkGBRate == 0 {
		config.NetworkGBRate = 0.05 // $0.05/GB
	}
	
	if config.DatabaseQueryRate == 0 {
		config.DatabaseQueryRate = 0.00001 // $0.00001/query
	}
	
	now := time.Now()
	billingStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	billingEnd := billingStart.AddDate(0, 1, -1)
	
	return &CostAttributionEngine{
		config:       config,
		services:     make(map[string]*ServiceCost),
		allocations:  make(map[string]*CostAllocation),
		resources:    make(map[string]*ResourceCost),
		billingStart: billingStart,
		billingEnd:   billingEnd,
	}
}

// RegisterService registers a service for cost tracking
func (cae *CostAttributionEngine) RegisterService(name, team, owner string) *ServiceCost {
	cae.mu.Lock()
	defer cae.mu.Unlock()
	
	service := &ServiceCost{
		ServiceName:   name,
		Team:          team,
		Owner:         owner,
		StartTime:     time.Now(),
		Tags:          make(map[string]string),
	}
	
	cae.services[name] = service
	return service
}

// RecordResourceUsage records resource usage for a service
func (cae *CostAttributionEngine) RecordResourceUsage(serviceName string, resource *ResourceCost) error {
	cae.mu.Lock()
	defer cae.mu.Unlock()
	
	service, ok := cae.services[serviceName]
	if !ok {
		return fmt.Errorf("service not found: %s", serviceName)
	}
	
	resource.ServiceName = serviceName
	resource.ResourceID = fmt.Sprintf("%s_%d", resource.ResourceType, time.Now().UnixNano())
	
	// Calculate cost based on resource type and usage
	switch resource.ResourceType {
	case "compute":
		resource.Cost = resource.Usage * cae.config.ComputeHourlyRate
		service.ComputeCost += resource.Cost
		service.CPUHours += resource.Usage
	case "storage":
		resource.Cost = resource.Usage * cae.config.StorageMonthlyRate
		service.StorageCost += resource.Cost
		service.StorageGB += resource.Usage
	case "network":
		resource.Cost = resource.Usage * cae.config.NetworkGBRate
		service.NetworkCost += resource.Cost
		service.NetworkGB += resource.Usage
	case "database":
		resource.Cost = resource.Usage * cae.config.DatabaseQueryRate
		service.DatabaseCost += resource.Cost
		service.QueryCount += int64(resource.Usage)
	}
	
	service.TotalCost += resource.Cost
	service.DirectCost += resource.Cost
	cae.resources[resource.ResourceID] = resource
	
	return nil
}

// AllocateCost allocates cost from one service to others
func (cae *CostAttributionEngine) AllocateCost(sourceService string, allocations map[string]float64, method string) error {
	cae.mu.Lock()
	defer cae.mu.Unlock()
	
	_, ok := cae.services[sourceService]
	if !ok {
		return fmt.Errorf("service not found: %s", sourceService)
	}
	
	allocation := &CostAllocation{
		AllocationID:     fmt.Sprintf("alloc_%d", time.Now().UnixNano()),
		SourceService:    sourceService,
		TargetServices:   allocations,
		AllocationMethod: method,
		Timestamp:        time.Now(),
	}
	
	cae.allocations[allocation.AllocationID] = allocation
	
	// Apply allocations
	for targetService, amount := range allocations {
		if target, ok := cae.services[targetService]; ok {
			target.TotalCost += amount
			target.AllocatedCost += amount
		}
	}
	
	return nil
}

// GetServiceCost returns cost for a specific service
func (cae *CostAttributionEngine) GetServiceCost(serviceName string) *ServiceCost {
	cae.mu.RLock()
	defer cae.mu.RUnlock()
	return cae.services[serviceName]
}

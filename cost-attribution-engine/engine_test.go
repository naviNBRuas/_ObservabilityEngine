package costing

import (
	"testing"
)

func TestNewCostAttributionEngine(t *testing.T) {
	config := Config{
		BillingCurrency: "USD",
	}
	
	engine := NewCostAttributionEngine(config)
	
	if engine == nil {
		t.Fatal("engine is nil")
	}
}

func TestRegisterService(t *testing.T) {
	engine := NewCostAttributionEngine(Config{})
	
	service := engine.RegisterService("api-service", "platform", "owner@example.com")
	
	if service == nil {
		t.Fatal("service is nil")
	}
	
	if service.ServiceName != "api-service" {
		t.Errorf("expected api-service, got %s", service.ServiceName)
	}
}

func TestRecordResourceUsage(t *testing.T) {
	engine := NewCostAttributionEngine(Config{
		ComputeHourlyRate: 0.05,
	})
	
	engine.RegisterService("test-service", "platform", "owner")
	
	resource := &ResourceCost{
		ResourceType: "compute",
		Usage:        10, // 10 CPU hours
	}
	
	err := engine.RecordResourceUsage("test-service", resource)
	if err != nil {
		t.Fatalf("failed to record usage: %v", err)
	}
	
	service := engine.GetServiceCost("test-service")
	if service == nil {
		t.Fatal("service is nil")
	}
	
	expectedCost := 10 * 0.05 // 0.50
	if service.ComputeCost < expectedCost-0.01 || service.ComputeCost > expectedCost+0.01 {
		t.Errorf("expected cost ~%f, got %f", expectedCost, service.ComputeCost)
	}
}

func TestCostAllocation(t *testing.T) {
	engine := NewCostAttributionEngine(Config{})
	
	engine.RegisterService("service-a", "platform", "owner")
	engine.RegisterService("service-b", "platform", "owner")
	
	allocations := map[string]float64{
		"service-b": 100.0,
	}
	
	err := engine.AllocateCost("service-a", allocations, "proportional")
	if err != nil {
		t.Fatalf("failed to allocate cost: %v", err)
	}
}

func TestGetCostBreakdown(t *testing.T) {
	engine := NewCostAttributionEngine(Config{
		ComputeHourlyRate: 0.05,
	})
	
	engine.RegisterService("service1", "team1", "owner")
	engine.RegisterService("service2", "team2", "owner")
	
	resource1 := &ResourceCost{
		ResourceType: "compute",
		Usage:        10,
	}
	
	resource2 := &ResourceCost{
		ResourceType: "compute",
		Usage:        20,
	}
	
	engine.RecordResourceUsage("service1", resource1)
	engine.RecordResourceUsage("service2", resource2)
	
	breakdown := engine.GetCostBreakdown()
	
	if breakdown == nil {
		t.Fatal("breakdown is nil")
	}
	
	if breakdown.TotalCost == 0 {
		t.Fatal("total cost is 0")
	}
}

func TestBudgetManager(t *testing.T) {
	engine := NewCostAttributionEngine(Config{})
	
	engine.RegisterService("api-service", "platform", "owner")
	
	budgetManager := NewBudgetManager(engine)
	budgetManager.SetBudget("api-service", 1000.0)
	
	alerts := budgetManager.CheckBudgetAlerts()
	
	if len(alerts) > 0 {
		t.Errorf("expected no alerts, got %d", len(alerts))
	}
}

func TestMultiCloudCostAnalyzer(t *testing.T) {
	engine := NewCostAttributionEngine(Config{})
	
	analyzer := NewMultiCloudCostAnalyzer(engine)
	
	distribution := analyzer.GetCloudDistribution()
	
	if distribution == nil {
		t.Fatal("distribution is nil")
	}
}

func TestCostSeparation(t *testing.T) {
	engine := NewCostAttributionEngine(Config{
		ComputeHourlyRate: 1.0,
	})
	
	engine.RegisterService("service-a", "team-a", "owner")
	engine.RegisterService("service-b", "team-b", "owner")
	
	// Record direct usage
	resource := &ResourceCost{
		ResourceType: "compute",
		Usage:        100, // $100
	}
	engine.RecordResourceUsage("service-b", resource)
	
	// Allocate cost from A to B
	allocations := map[string]float64{
		"service-b": 50.0,
	}
	engine.AllocateCost("service-a", allocations, "direct")
	
	serviceB := engine.GetServiceCost("service-b")
	
	if serviceB.TotalCost != 150.0 {
		t.Errorf("expected total cost 150, got %f", serviceB.TotalCost)
	}
	
	if serviceB.DirectCost != 100.0 {
		t.Errorf("expected direct cost 100, got %f", serviceB.DirectCost)
	}
	
	if serviceB.AllocatedCost != 50.0 {
		t.Errorf("expected allocated cost 50, got %f", serviceB.AllocatedCost)
	}
	
	// Check breakdown
	breakdown := engine.GetCostBreakdown()
	found := false
	for _, s := range breakdown.Services {
		if s.ServiceName == "service-b" {
			found = true
			if s.DirectCost != 100.0 {
				t.Errorf("breakdown direct cost mismatch: %f", s.DirectCost)
			}
			if s.AllocatedCost != 50.0 {
				t.Errorf("breakdown allocated cost mismatch: %f", s.AllocatedCost)
			}
		}
	}
	
	if !found {
		t.Error("service-b not found in breakdown")
	}
}

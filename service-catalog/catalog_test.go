package catalog

import (
	"testing"
	"time"
)

func TestNewServiceCatalog(t *testing.T) {
	config := Config{
		EnableAutoDiscovery: true,
	}

	catalog := NewServiceCatalog(config, nil)

	if catalog == nil {
		t.Fatal("catalog is nil")
	}
}

func TestRegisterService(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	service := &Service{
		Name:        "api-service",
		Description: "Main API",
		Team:        "platform",
		Owner:       "owner@example.com",
		Type:        "api",
	}

	registered, err := catalog.RegisterService(service)
	if err != nil {
		t.Fatalf("failed to register: %v", err)
	}

	if registered == nil {
		t.Fatal("registered service is nil")
	}

	if registered.ID == "" {
		t.Fatal("service ID is empty")
	}
}

func TestRegisterTeam(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	team := &Team{
		Name:  "platform",
		Owner: "lead@example.com",
	}

	registered, err := catalog.RegisterTeam(team)
	if err != nil {
		t.Fatalf("failed to register team: %v", err)
	}

	if registered == nil {
		t.Fatal("team is nil")
	}

	if registered.ID == "" {
		t.Fatal("team ID is empty")
	}
}

func TestRecordDependency(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	service1, _ := catalog.RegisterService(&Service{Name: "api", Team: "platform", Owner: "owner"})
	service2, _ := catalog.RegisterService(&Service{Name: "database", Team: "platform", Owner: "owner"})

	err := catalog.RecordDependency(service1.ID, service2.ID, "synchronous")
	if err != nil {
		t.Fatalf("failed to record dependency: %v", err)
	}
}

func TestCreateSLO(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	service, _ := catalog.RegisterService(&Service{Name: "api", Team: "platform", Owner: "owner"})

	slo, err := catalog.CreateSLO(service.ID, "Availability", "availability", 99.9)
	if err != nil {
		t.Fatalf("failed to create SLO: %v", err)
	}

	if slo == nil {
		t.Fatal("slo is nil")
	}

	if slo.Target != 99.9 {
		t.Errorf("expected 99.9, got %f", slo.Target)
	}
}

func TestSearchServices(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	catalog.RegisterService(&Service{
		Name:        "api",
		Team:        "platform",
		Type:        "api",
		Owner:       "owner",
		Environment: "prod",
	})

	catalog.RegisterService(&Service{
		Name:        "worker",
		Team:        "backend",
		Type:        "worker",
		Owner:       "owner",
		Environment: "prod",
	})

	results, err := catalog.SearchServices(map[string]string{"team": "platform"})
	if err != nil {
		t.Fatalf("failed to search: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}

	if results[0].Name != "api" {
		t.Errorf("expected api, got %s", results[0].Name)
	}
}

func TestGetDependencyGraph(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	service1, _ := catalog.RegisterService(&Service{Name: "api", Team: "platform", Owner: "owner"})
	service2, _ := catalog.RegisterService(&Service{Name: "db", Team: "platform", Owner: "owner"})

	catalog.RecordDependency(service1.ID, service2.ID, "synchronous")

	graph, err := catalog.GetDependencyGraph()
	if err != nil {
		t.Fatalf("failed to get graph: %v", err)
	}

	if graph == nil {
		t.Fatal("graph is nil")
	}

	if len(graph.Dependencies) != 1 {
		t.Errorf("expected 1 dependency, got %d", len(graph.Dependencies))
	}
}

func TestGetServiceImpact(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	service1, _ := catalog.RegisterService(&Service{Name: "api", Team: "platform", Owner: "owner"})
	service2, _ := catalog.RegisterService(&Service{Name: "db", Team: "platform", Owner: "owner"})

	catalog.RecordDependency(service1.ID, service2.ID, "synchronous")

	impact, err := catalog.GetServiceImpact(service2.ID)
	if err != nil {
		t.Fatalf("failed to get impact: %v", err)
	}

	if len(impact) != 1 {
		t.Errorf("expected 1 impacted service, got %d", len(impact))
	}
}

func TestUpdateServiceStatus(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	service, _ := catalog.RegisterService(&Service{Name: "api", Team: "platform", Owner: "owner"})

	err := catalog.UpdateServiceStatus(service.ID, "critical")
	if err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	updated, err := catalog.GetService(service.ID)
	if err != nil {
		t.Fatalf("failed to get service: %v", err)
	}
	if updated.HealthStatus != "critical" {
		t.Errorf("expected critical, got %s", updated.HealthStatus)
	}
}

func TestGetCatalogStats(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	catalog.RegisterService(&Service{Name: "api", Team: "platform", Owner: "owner"})
	catalog.RegisterService(&Service{Name: "worker", Team: "backend", Owner: "owner"})

	stats, err := catalog.GetCatalogStats()
	if err != nil {
		t.Fatalf("failed to get stats: %v", err)
	}

	if stats == nil {
		t.Fatal("stats is nil")
	}

	if stats["total_services"] != 2 {
		t.Errorf("expected 2 services, got %v", stats["total_services"])
	}
}

func TestDeprecateService(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	service, _ := catalog.RegisterService(&Service{Name: "api", Team: "platform", Owner: "owner"})

	decommissionDate := time.Now().Add(30 * 24 * time.Hour)
	err := catalog.DeprecateService(service.ID, decommissionDate)

	if err != nil {
		t.Fatalf("failed to deprecate: %v", err)
	}

	updated, err := catalog.GetService(service.ID)
	if err != nil {
		t.Fatalf("failed to get service: %v", err)
	}
	if updated.Status != "deprecated" {
		t.Errorf("expected deprecated, got %s", updated.Status)
	}
}

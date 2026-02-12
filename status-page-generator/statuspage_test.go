package statuspages

import (
	"testing"
	"time"
)

func TestNewStatusPageGenerator(t *testing.T) {
	config := Config{
		Domain: "status.example.com",
	}
	
	generator := NewStatusPageGenerator(config)
	
	if generator == nil {
		t.Fatal("generator is nil")
	}
}

func TestCreateStatusPage(t *testing.T) {
	generator := NewStatusPageGenerator(Config{})
	
	page := generator.CreateStatusPage("prod-status", true)
	
	if page == nil {
		t.Fatal("page is nil")
	}
	
	if page.Name != "prod-status" {
		t.Errorf("expected prod-status, got %s", page.Name)
	}
	
	if !page.IsPublic {
		t.Fatal("page should be public")
	}
}

func TestAddComponent(t *testing.T) {
	generator := NewStatusPageGenerator(Config{})
	
	page := generator.CreateStatusPage("prod-status", true)
	
	component := &Component{
		Name:        "API Server",
		Description: "Main API service",
		Status:      "operational",
	}
	
	err := generator.AddComponent(page.ID, component)
	if err != nil {
		t.Fatalf("failed to add component: %v", err)
	}
	
	if len(page.Components) != 1 {
		t.Errorf("expected 1 component, got %d", len(page.Components))
	}
}

func TestCreateIncident(t *testing.T) {
	generator := NewStatusPageGenerator(Config{})
	
	page := generator.CreateStatusPage("prod-status", true)
	
	component := &Component{
		Name:   "API Server",
		Status: "operational",
	}
	generator.AddComponent(page.ID, component)
	
	incident, err := generator.CreateIncident(page.ID, "API Outage", "Complete outage", []string{page.Components[0].ID})
	
	if err != nil {
		t.Fatalf("failed to create incident: %v", err)
	}
	
	if incident == nil {
		t.Fatal("incident is nil")
	}
	
	if incident.Status != "investigating" {
		t.Errorf("expected investigating, got %s", incident.Status)
	}
}

func TestUpdateIncidentStatus(t *testing.T) {
	generator := NewStatusPageGenerator(Config{})
	
	page := generator.CreateStatusPage("prod-status", true)
	component := &Component{Name: "API", Status: "operational"}
	generator.AddComponent(page.ID, component)
	
	incident, _ := generator.CreateIncident(page.ID, "Outage", "Outage", []string{page.Components[0].ID})
	
	err := generator.UpdateIncidentStatus(incident.ID, "identified", "Root cause found")
	if err != nil {
		t.Fatalf("failed to update: %v", err)
	}
	
	if len(incident.Updates) != 1 {
		t.Errorf("expected 1 update, got %d", len(incident.Updates))
	}
}

func TestResolveIncident(t *testing.T) {
	generator := NewStatusPageGenerator(Config{})
	
	page := generator.CreateStatusPage("prod-status", true)
	component := &Component{Name: "API", Status: "operational"}
	generator.AddComponent(page.ID, component)
	
	incident, _ := generator.CreateIncident(page.ID, "Outage", "Outage", []string{page.Components[0].ID})
	
	err := generator.ResolveIncident(incident.ID)
	if err != nil {
		t.Fatalf("failed to resolve: %v", err)
	}
	
	if incident.Status != "resolved" {
		t.Errorf("expected resolved, got %s", incident.Status)
	}
	
	if incident.ResolvedAt == nil {
		t.Fatal("resolved at is nil")
	}
}

func TestScheduleMaintenance(t *testing.T) {
	generator := NewStatusPageGenerator(Config{})
	
	page := generator.CreateStatusPage("prod-status", true)
	component := &Component{Name: "API", Status: "operational"}
	generator.AddComponent(page.ID, component)
	
	start := time.Now().Add(24 * time.Hour)
	end := start.Add(2 * time.Hour)
	
	maintenance := generator.ScheduleMaintenance("Database Upgrade", start, end, []string{page.Components[0].ID})
	
	if maintenance == nil {
		t.Fatal("maintenance is nil")
	}
	
	if maintenance.Status != "scheduled" {
		t.Errorf("expected scheduled, got %s", maintenance.Status)
	}
}

func TestGetStatusPageMetrics(t *testing.T) {
	generator := NewStatusPageGenerator(Config{})
	
	page := generator.CreateStatusPage("prod-status", true)
	component := &Component{Name: "API", Status: "operational"}
	generator.AddComponent(page.ID, component)
	
	incident, _ := generator.CreateIncident(page.ID, "Outage", "Outage", []string{page.Components[0].ID})
	
	// Simulate duration
	time.Sleep(10 * time.Millisecond)
	
	generator.ResolveIncident(incident.ID)
	page.RecentIncidents = append(page.RecentIncidents, incident)
	
	metrics := generator.GetStatusPageMetrics(page.ID)
	
	if metrics == nil {
		t.Fatal("metrics is nil")
	}
	
	if metrics.TotalResolved != 1 {
		t.Errorf("expected 1 resolved, got %d", metrics.TotalResolved)
	}
	
	if metrics.Uptime == 100.0 {
		// It should be slightly less than 100 due to the outage
		// But 10ms in 30 days is negligible, floating point precision might make it 100.
		// Let's manually set duration to be significant for the test
		incident.Duration = 24 * time.Hour 
		start := time.Now().Add(-25 * time.Hour)
		end := time.Now().Add(-1 * time.Hour)
		incident.StartedAt = start
		incident.ResolvedAt = &end
		
		metrics = generator.GetStatusPageMetrics(page.ID)
		if metrics.Uptime >= 100.0 {
			t.Errorf("expected uptime < 100, got %f", metrics.Uptime)
		}
	}
}
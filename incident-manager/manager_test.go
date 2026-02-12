package incidentmanager

import (
	"testing"
	"time"
)

func TestNewIncidentManager(t *testing.T) {
	config := &Config{}
	
	manager := NewIncidentManager(config)
	
	if manager == nil {
		t.Fatal("manager is nil")
	}
}

func TestCreateIncident(t *testing.T) {
	manager := NewIncidentManager(&Config{})
	
	incident, err := manager.CreateIncident(
		"Database Outage",
		"Database service is unavailable",
		SeverityCritical,
		[]string{"prod-database"},
	)
	
	if err != nil {
		t.Fatalf("failed to create incident: %v", err)
	}

	if incident == nil {
		t.Fatal("incident is nil")
	}
	
	if incident.ID == "" {
		t.Fatal("incident ID is empty")
	}
	
	if incident.Status != StatusNew {
		t.Errorf("expected new status, got %s", incident.Status)
	}
}

func TestUpdateIncidentStatus(t *testing.T) {
	manager := NewIncidentManager(&Config{})
	
	incident, _ := manager.CreateIncident(
		"Database Outage",
		"Database service is unavailable",
		SeverityCritical,
		[]string{"prod-database"},
	)
	
	err := manager.UpdateStatus(incident.ID, StatusInvestigating, "Investigating root cause")
	if err != nil {
		t.Fatalf("failed to update: %v", err)
	}
	
	if incident.Status != StatusInvestigating {
		t.Errorf("expected investigating, got %s", incident.Status)
	}
}

func TestAddUpdate(t *testing.T) {
	manager := NewIncidentManager(&Config{})
	
	incident, _ := manager.CreateIncident(
		"Database Outage",
		"Database service is unavailable",
		SeverityCritical,
		[]string{"prod-database"},
	)
	
	err := manager.AddUpdate(incident.ID, "user@example.com", "Found a log file with errors")
	if err != nil {
		t.Fatalf("failed to add update: %v", err)
	}
	
	// Check timeline
	if len(incident.Timeline) < 2 { // 1 for creation, 1 for update
		t.Errorf("expected at least 2 timeline events, got %d", len(incident.Timeline))
	}
	
	lastEvent := incident.Timeline[len(incident.Timeline)-1]
	if lastEvent.Type != "comment" {
		t.Errorf("expected event type comment, got %s", lastEvent.Type)
	}
	if lastEvent.Description != "Found a log file with errors" {
		t.Errorf("expected description match, got %s", lastEvent.Description)
	}
}

func TestAssignResponder(t *testing.T) {
	manager := NewIncidentManager(&Config{})
	
	// Register a responder first
	responder := &Responder{
		ID:    "res-1",
		Name:  "John Doe",
		Email: "user@example.com",
		Role:  "SRE",
	}
	manager.RegisterResponder(responder)

	incident, _ := manager.CreateIncident(
		"Database Outage",
		"Database service is unavailable",
		SeverityCritical,
		[]string{"prod-database"},
	)
	
	err := manager.AssignResponder(incident.ID, responder.ID, "commander")
	if err != nil {
		t.Fatalf("failed to assign: %v", err)
	}
	
	if len(incident.Responders) != 1 {
		t.Errorf("expected 1 responder, got %d", len(incident.Responders))
	}
	
	if incident.Commander != responder.ID {
		t.Errorf("expected commander %s, got %s", responder.ID, incident.Commander)
	}
}

func TestResolveIncident(t *testing.T) {
	manager := NewIncidentManager(&Config{})
	
	incident, _ := manager.CreateIncident(
		"Database Outage",
		"Database service is unavailable",
		SeverityCritical,
		[]string{"prod-database"},
	)
	
	err := manager.UpdateStatus(incident.ID, StatusResolved, "Service restored")
	if err != nil {
		t.Fatalf("failed to resolve: %v", err)
	}
	
	if incident.Status != StatusResolved {
		t.Errorf("expected resolved, got %s", incident.Status)
	}
	
	if incident.ResolvedAt == nil {
		t.Fatal("resolved at is nil")
	}
}

func TestGetIncident(t *testing.T) {
	manager := NewIncidentManager(&Config{})
	
	incident, _ := manager.CreateIncident(
		"Database Outage",
		"Database service is unavailable",
		SeverityCritical,
		[]string{"prod-database"},
	)
	
	retrieved, err := manager.GetIncident(incident.ID)
	if err != nil {
		t.Fatalf("failed to get incident: %v", err)
	}
	
	if retrieved == nil {
		t.Fatal("retrieved incident is nil")
	}
	
	if retrieved.ID != incident.ID {
		t.Errorf("expected %s, got %s", incident.ID, retrieved.ID)
	}
}

func TestListIncidents(t *testing.T) {
	manager := NewIncidentManager(&Config{})
	
	manager.CreateIncident("Outage 1", "Description 1", SeverityCritical, []string{"service1"})
	manager.CreateIncident("Outage 2", "Description 2", SeverityHigh, []string{"service2"})
	
	// Allow unique IDs to be generated
	time.Sleep(10 * time.Millisecond)

	incidents := manager.ListIncidents(StatusNew, "")
	
	// CreateIncident sets status to StatusNew
	if len(incidents) != 2 {
		t.Errorf("expected 2 incidents, got %d", len(incidents))
	}
}

func TestGeneratePostMortem(t *testing.T) {
	manager := NewIncidentManager(&Config{})
	
	incident, _ := manager.CreateIncident(
		"Database Outage",
		"Database service is unavailable",
		SeverityCritical,
		[]string{"prod-database"},
	)
	
	// Must be resolved first
	manager.UpdateStatus(incident.ID, StatusResolved, "Service restored")
	
	postMortem, err := manager.GeneratePostMortem(incident.ID)
	
	if err != nil {
		t.Fatalf("failed to create postmortem: %v", err)
	}
	
	if postMortem == nil {
		t.Fatal("postmortem is nil")
	}
	
	if postMortem.IncidentID != incident.ID {
		t.Errorf("expected incident ID %s, got %s", incident.ID, postMortem.IncidentID)
	}
}

func TestGetStats(t *testing.T) {
	manager := NewIncidentManager(&Config{})
	
	manager.CreateIncident("Outage", "Description", SeverityCritical, []string{"service"})
	
	stats := manager.GetStats()
	
	if stats == nil {
		t.Fatal("stats is nil")
	}
	
	if stats["total"] != 1 {
		t.Errorf("expected total 1, got %v", stats["total"])
	}
}


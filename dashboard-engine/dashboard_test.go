package dashboard

import (
	"strings"
	"testing"
)

func TestNewDashboardEngine(t *testing.T) {
	config := Config{
		Enabled: true,
		Theme:   "light",
	}
	
	engine := NewDashboardEngine(config)
	
	if engine == nil {
		t.Fatal("engine is nil")
	}
}

func TestCreateDashboard(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	
	dashboard := engine.CreateDashboard("test-dashboard", "default")
	
	if dashboard == nil {
		t.Fatal("dashboard is nil")
	}
	
	if dashboard.Name != "test-dashboard" {
		t.Errorf("expected test-dashboard, got %s", dashboard.Name)
	}
}

func TestAddPanel(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	
	dashboard := engine.CreateDashboard("test", "default")
	
	panel := &Panel{
		Title: "CPU Usage",
		Type:  "timeseries",
		DataSource: "prometheus",
	}
	
	err := engine.AddPanel(dashboard.ID, panel)
	if err != nil {
		t.Fatalf("failed to add panel: %v", err)
	}
	
	if len(dashboard.Panels) != 1 {
		t.Errorf("expected 1 panel, got %d", len(dashboard.Panels))
	}
}

func TestAddVariable(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	
	dashboard := engine.CreateDashboard("test", "default")
	
	variable := &DashboardVariable{
		Name:  "instance",
		Type:  "query",
		Value: "server1",
	}
	
	err := engine.AddVariable(dashboard.ID, variable)
	if err != nil {
		t.Fatalf("failed to add variable: %v", err)
	}
	
	if len(dashboard.Variables) != 1 {
		t.Errorf("expected 1 variable, got %d", len(dashboard.Variables))
	}
}

func TestUpdatePanel(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	
	dashboard := engine.CreateDashboard("test", "default")
	
	panel := &Panel{
		Title: "CPU Usage",
		Type:  "timeseries",
	}
	
	engine.AddPanel(dashboard.ID, panel)
	panelID := dashboard.Panels[0].ID
	
	updatedPanel := &Panel{
		Title: "Memory Usage",
		Type:  "gauge",
	}
	
	err := engine.UpdatePanel(dashboard.ID, panelID, updatedPanel)
	if err != nil {
		t.Fatalf("failed to update panel: %v", err)
	}
	
	if dashboard.Panels[0].Title != "Memory Usage" {
		t.Errorf("expected Memory Usage, got %s", dashboard.Panels[0].Title)
	}
}

func TestRemovePanel(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	
	dashboard := engine.CreateDashboard("test", "default")
	
	panel := &Panel{
		Title: "CPU Usage",
		Type:  "timeseries",
	}
	
	engine.AddPanel(dashboard.ID, panel)
	panelID := dashboard.Panels[0].ID
	
	err := engine.RemovePanel(dashboard.ID, panelID)
	if err != nil {
		t.Fatalf("failed to remove panel: %v", err)
	}
	
	if len(dashboard.Panels) != 0 {
		t.Errorf("expected 0 panels, got %d", len(dashboard.Panels))
	}
}

func TestGetDashboard(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	
	dashboard := engine.CreateDashboard("test", "default")
	
	retrieved := engine.GetDashboard(dashboard.ID)
	
	if retrieved == nil {
		t.Fatal("dashboard is nil")
	}
	
	if retrieved.Name != "test" {
		t.Errorf("expected test, got %s", retrieved.Name)
	}
}

func TestListDashboards(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	
	engine.CreateDashboard("dash1", "default")
	engine.CreateDashboard("dash2", "default")
	engine.CreateDashboard("dash3", "other")
	
	dashboards := engine.ListDashboards("default")
	
	if len(dashboards) != 2 {
		t.Errorf("expected 2 dashboards, got %d", len(dashboards))
	}
}

func TestSaveAsTemplate(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	
	dashboard := engine.CreateDashboard("test", "default")
	dashboard.Owner = "user@example.com"
	
	template, err := engine.SaveAsTemplate(dashboard.ID, "test-template")
	if err != nil {
		t.Fatalf("failed to save template: %v", err)
	}
	
	if template == nil {
		t.Fatal("template is nil")
	}
}

func TestApplyTemplate(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	
	dashboard := engine.CreateDashboard("original", "default")
	template, _ := engine.SaveAsTemplate(dashboard.ID, "template")
	
	newDashboard, err := engine.ApplyTemplate(template.ID, "from-template", "default")
	if err != nil {
		t.Fatalf("failed to apply template: %v", err)
	}
	
	if newDashboard == nil {
		t.Fatal("dashboard is nil")
	}
	
	if newDashboard.Name != "from-template" {
		t.Errorf("expected from-template, got %s", newDashboard.Name)
	}
}

func TestExportDashboard(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	
	dashboard := engine.CreateDashboard("test", "default")
	engine.AddPanel(dashboard.ID, &Panel{
		Title: "Test Panel",
		Type:  "timeseries",
	})
	
	yamlStr, err := engine.ExportDashboard(dashboard.ID)
	if err != nil {
		t.Fatalf("failed to export: %v", err)
	}
	
	if yamlStr == "" {
		t.Fatal("yaml is empty")
	}

	if !strings.Contains(yamlStr, "name: test") {
		t.Error("yaml should contain dashboard name")
	}
	if !strings.Contains(yamlStr, "title: Test Panel") {
		t.Error("yaml should contain panel title")
	}
}

func TestImportDashboard(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	yamlStr := `
name: Imported Dashboard
namespace: imported
panels:
  - title: Imported Panel
    type: timeseries
`
	dashboard, err := engine.ImportDashboard(yamlStr, "imported")
	if err != nil {
		t.Fatalf("failed to import: %v", err)
	}

	if dashboard.Name != "Imported Dashboard" {
		t.Errorf("expected Imported Dashboard, got %s", dashboard.Name)
	}
	if len(dashboard.Panels) != 1 {
		t.Errorf("expected 1 panel, got %d", len(dashboard.Panels))
	}
	if dashboard.Panels[0].Title != "Imported Panel" {
		t.Errorf("expected Imported Panel, got %s", dashboard.Panels[0].Title)
	}
}

func TestValidation(t *testing.T) {
	engine := NewDashboardEngine(Config{})
	dashboard := engine.CreateDashboard("test", "default")
	
	// Test invalid panel type
	err := engine.AddPanel(dashboard.ID, &Panel{
		Title: "Bad Panel",
		Type:  "invalid-type",
	})
	if err == nil {
		t.Error("expected error for invalid panel type")
	}

	// Test missing title
	err = engine.AddPanel(dashboard.ID, &Panel{
		Type: "timeseries",
	})
		if err == nil {
			t.Error("expected error for missing panel title")
		}
	}
	
	func TestImportDashboardLimit(t *testing.T) {
		config := Config{
			MaxPanelsPerDashboard: 2,
		}
		engine := NewDashboardEngine(config)
		
		yamlStr := `
	name: Big Dashboard
	panels:
	  - title: P1
	    type: timeseries
	  - title: P2
	    type: timeseries
	  - title: P3
	    type: timeseries
	`
		_, err := engine.ImportDashboard(yamlStr, "default")
		if err == nil {
			t.Error("expected error for exceeding panel limit")
		}
	}
	
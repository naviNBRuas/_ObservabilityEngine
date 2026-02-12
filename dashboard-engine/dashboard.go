// Package dashboard provides YAML-based dashboard configuration and rendering.
package dashboard

import (
	"fmt"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// DashboardEngine manages dashboard configuration and rendering
type DashboardEngine struct {
	config       Config
	dashboards   map[string]*Dashboard
	templates    map[string]*DashboardTemplate
	visualizations []Visualization
	mu           sync.RWMutex
}

// Config configures the dashboard engine
type Config struct {
	Enabled             bool
	Theme               string // "light", "dark"
	RefreshInterval     time.Duration
	DefaultHeight       int
	DefaultWidth        int
	MaxPanelsPerDashboard int
	EnableSharing       bool
	EnableExport        bool
}

// Dashboard represents a complete dashboard
type Dashboard struct {
	ID               string   `yaml:"id,omitempty"`
	Name             string   `yaml:"name"`
	Description      string   `yaml:"description,omitempty"`
	Namespace        string   `yaml:"namespace"`
	Tags             []string `yaml:"tags,omitempty"`
	
	// Layout
	Panels           []*Panel    `yaml:"panels"`
	Layout           *GridLayout `yaml:"layout,omitempty"`
	
	// Metadata
	Owner            string    `yaml:"owner,omitempty"`
	CreatedAt        time.Time `yaml:"created_at,omitempty"`
	UpdatedAt        time.Time `yaml:"updated_at,omitempty"`
	Version          string    `yaml:"version,omitempty"`
	
	// Sharing
	IsPublic         bool     `yaml:"is_public,omitempty"`
	SharedWith       []string `yaml:"shared_with,omitempty"`
	
	// Variables
	Variables        []*DashboardVariable `yaml:"variables,omitempty"`
	
	// Settings
	RefreshInterval  time.Duration `yaml:"refresh_interval,omitempty"`
	TimeRange        *TimeRange    `yaml:"time_range,omitempty"`
	
	// YAML configuration
	YAMLConfig       string `yaml:"-"` // Don't export this
}

// Validate checks if the dashboard is valid
func (d *Dashboard) Validate() error {
	if d.Name == "" {
		return fmt.Errorf("dashboard name is required")
	}
	for _, p := range d.Panels {
		if err := p.Validate(); err != nil {
			return fmt.Errorf("panel validation failed: %w", err)
		}
	}
	return nil
}

// Panel represents a dashboard panel
type Panel struct {
	ID               string `yaml:"id,omitempty"`
	Title            string `yaml:"title"`
	Type             string `yaml:"type"` // "timeseries", "stat", "gauge", "table", "heatmap", "piechart"
	
	// Data
	DataSource       string `yaml:"datasource,omitempty"`
	Query            string `yaml:"query,omitempty"`
	
	// Visualization
	Visualization    *VisualizationConfig `yaml:"visualization,omitempty"`
	
	// Layout
	GridPos          *GridPosition `yaml:"grid_pos,omitempty"`
	
	// Thresholds
	Thresholds       []Threshold `yaml:"thresholds,omitempty"`
	
	// Options
	Options          map[string]interface{} `yaml:"options,omitempty"`
}

// Validate checks if the panel is valid
func (p *Panel) Validate() error {
	if p.Title == "" {
		return fmt.Errorf("panel title is required")
	}
	if p.Type == "" {
		return fmt.Errorf("panel type is required")
	}
	// Basic validation for common types
	validTypes := map[string]bool{
		"timeseries": true,
		"stat":       true,
		"gauge":      true,
		"table":      true,
		"heatmap":    true,
		"piechart":   true,
		"graph":      true, // Supported in README
		"logs":       true, // Supported in README
	}
	if !validTypes[p.Type] {
		return fmt.Errorf("invalid panel type: %s", p.Type)
	}
	return nil
}

// GridPosition represents panel position in grid
type GridPosition struct {
	X      int `yaml:"x"`
	Y      int `yaml:"y"`
	Width  int `yaml:"w"`
	Height int `yaml:"h"`
}

// VisualizationConfig configures visualization
type VisualizationConfig struct {
	Type        string                 `yaml:"type"`
	Options     map[string]interface{} `yaml:"options,omitempty"`
	FieldConfig *FieldConfig           `yaml:"field_config,omitempty"`
}

// FieldConfig configures field-specific settings
type FieldConfig struct {
	Custom    map[string]interface{} `yaml:"custom,omitempty"`
	Overrides []FieldOverride        `yaml:"overrides,omitempty"`
}

// FieldOverride overrides field settings
type FieldOverride struct {
	Matcher string                 `yaml:"matcher"`
	Properties map[string]interface{} `yaml:"properties"`
}

// Threshold represents a threshold for alerting
type Threshold struct {
	Value       float64 `yaml:"value"`
	Color       string  `yaml:"color"`
	State       string  `yaml:"state"` // "ok", "warning", "critical"
}

// GridLayout represents dashboard grid layout
type GridLayout struct {
	Columns      int `yaml:"columns"`
	Rows         int `yaml:"rows"`
	CellHeight   int `yaml:"cell_height"`
	CellGap      int `yaml:"cell_gap"`
}

// DashboardVariable represents a dashboard variable
type DashboardVariable struct {
	Name             string      `yaml:"name"`
	Label            string      `yaml:"label,omitempty"`
	Type             string      `yaml:"type"` // "query", "custom", "textbox", "interval"
	Value            interface{} `yaml:"value,omitempty"`
	DefaultValue     interface{} `yaml:"default_value,omitempty"`
	Options          []string    `yaml:"options,omitempty"`
	IncludeAll       bool        `yaml:"include_all,omitempty"`
	AllValue         string      `yaml:"all_value,omitempty"`
}

// TimeRange represents a time range
type TimeRange struct {
	From    time.Time `yaml:"from"`
	To      time.Time `yaml:"to"`
	Display string    `yaml:"display"` // "1h", "6h", "24h", "7d", "30d"
}

// Visualization represents a visualization
type Visualization struct {
	ID               string                 `yaml:"id"`
	Type             string                 `yaml:"type"`
	Name             string                 `yaml:"name"`
	Config           map[string]interface{} `yaml:"config"`
	CreatedAt        time.Time              `yaml:"created_at"`
	UpdatedAt        time.Time              `yaml:"updated_at"`
}

// DashboardTemplate represents a reusable dashboard template
type DashboardTemplate struct {
	ID               string               `yaml:"id"`
	Name             string               `yaml:"name"`
	Description      string               `yaml:"description"`
	Category         string               `yaml:"category"`
	
	// Template content
	Panels           []*Panel             `yaml:"panels"`
	Variables        []*DashboardVariable `yaml:"variables"`
	
	// Metadata
	Version          string    `yaml:"version"`
	Author           string    `yaml:"author"`
	
	// Usage
	InstallCount     int64     `yaml:"install_count"`
	UpdatedAt        time.Time `yaml:"updated_at"`
}

// NewDashboardEngine creates a new dashboard engine
func NewDashboardEngine(config Config) *DashboardEngine {
	if config.RefreshInterval == 0 {
		config.RefreshInterval = 30 * time.Second
	}
	
	if config.DefaultHeight == 0 {
		config.DefaultHeight = 8
	}
	
	if config.DefaultWidth == 0 {
		config.DefaultWidth = 12
	}
	
	if config.MaxPanelsPerDashboard == 0 {
		config.MaxPanelsPerDashboard = 100
	}
	
	return &DashboardEngine{
		config:         config,
		dashboards:     make(map[string]*Dashboard),
		templates:      make(map[string]*DashboardTemplate),
		visualizations: []Visualization{},
	}
}

// CreateDashboard creates a new dashboard
func (de *DashboardEngine) CreateDashboard(name, namespace string) *Dashboard {
	de.mu.Lock()
	defer de.mu.Unlock()
	
	dashboard := &Dashboard{
		ID:              fmt.Sprintf("dash_%d", time.Now().UnixNano()),
		Name:            name,
		Namespace:       namespace,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		Panels:          []*Panel{},
		Variables:       []*DashboardVariable{},
		RefreshInterval: de.config.RefreshInterval,
		Layout: &GridLayout{
			Columns:  24,
			Rows:     10,
			CellHeight: 10,
			CellGap:  10,
		},
	}
	
	de.dashboards[dashboard.ID] = dashboard
	return dashboard
}

// AddPanel adds a panel to a dashboard
func (de *DashboardEngine) AddPanel(dashboardID string, panel *Panel) error {
	de.mu.Lock()
	defer de.mu.Unlock()
	
	if err := panel.Validate(); err != nil {
		return err
	}

	dashboard, ok := de.dashboards[dashboardID]
	if !ok {
		return fmt.Errorf("dashboard not found: %s", dashboardID)
	}
	
	if len(dashboard.Panels) >= de.config.MaxPanelsPerDashboard {
		return fmt.Errorf("maximum panels reached: %d", de.config.MaxPanelsPerDashboard)
	}
	
	panel.ID = fmt.Sprintf("panel_%d", time.Now().UnixNano())
	
	// Auto-position if not specified
	if panel.GridPos == nil {
		panel.GridPos = &GridPosition{
			X:      0,
			Y:      len(dashboard.Panels) * 8,
			Width:  12,
			Height: de.config.DefaultHeight,
		}
	}
	
	dashboard.Panels = append(dashboard.Panels, panel)
	dashboard.UpdatedAt = time.Now()
	
	return nil
}

// AddVariable adds a variable to a dashboard
func (de *DashboardEngine) AddVariable(dashboardID string, variable *DashboardVariable) error {
	de.mu.Lock()
	defer de.mu.Unlock()
	
	dashboard, ok := de.dashboards[dashboardID]
	if !ok {
		return fmt.Errorf("dashboard not found: %s", dashboardID)
	}
	
	dashboard.Variables = append(dashboard.Variables, variable)
	dashboard.UpdatedAt = time.Now()
	
	return nil
}

// UpdatePanel updates a panel in a dashboard
func (de *DashboardEngine) UpdatePanel(dashboardID, panelID string, panel *Panel) error {
	de.mu.Lock()
	defer de.mu.Unlock()
	
	if err := panel.Validate(); err != nil {
		return err
	}

	dashboard, ok := de.dashboards[dashboardID]
	if !ok {
		return fmt.Errorf("dashboard not found: %s", dashboardID)
	}
	
	for i, p := range dashboard.Panels {
		if p.ID == panelID {
			panel.ID = panelID
			dashboard.Panels[i] = panel
			dashboard.UpdatedAt = time.Now()
			return nil
		}
	}
	
	return fmt.Errorf("panel not found: %s", panelID)
}

// RemovePanel removes a panel from a dashboard
func (de *DashboardEngine) RemovePanel(dashboardID, panelID string) error {
	de.mu.Lock()
	defer de.mu.Unlock()
	
	dashboard, ok := de.dashboards[dashboardID]
	if !ok {
		return fmt.Errorf("dashboard not found: %s", dashboardID)
	}
	
	for i, p := range dashboard.Panels {
		if p.ID == panelID {
			dashboard.Panels = append(dashboard.Panels[:i], dashboard.Panels[i+1:]...)
			dashboard.UpdatedAt = time.Now()
			return nil
		}
	}
	
	return fmt.Errorf("panel not found: %s", panelID)
}

// GetDashboard returns a dashboard
func (de *DashboardEngine) GetDashboard(dashboardID string) *Dashboard {
	de.mu.RLock()
	defer de.mu.RUnlock()
	return de.dashboards[dashboardID]
}

// ListDashboards returns all dashboards in a namespace
func (de *DashboardEngine) ListDashboards(namespace string) []*Dashboard {
	de.mu.RLock()
	defer de.mu.RUnlock()
	
	dashboards := []*Dashboard{}
	for _, dashboard := range de.dashboards {
		if dashboard.Namespace == namespace {
			dashboards = append(dashboards, dashboard)
		}
	}
	
	return dashboards
}

// DeleteDashboard deletes a dashboard
func (de *DashboardEngine) DeleteDashboard(dashboardID string) error {
	de.mu.Lock()
	defer de.mu.Unlock()
	
	if _, ok := de.dashboards[dashboardID]; !ok {
		return fmt.Errorf("dashboard not found: %s", dashboardID)
	}
	
	delete(de.dashboards, dashboardID)
	return nil
}

// SaveAsTemplate saves a dashboard as a template
func (de *DashboardEngine) SaveAsTemplate(dashboardID, templateName string) (*DashboardTemplate, error) {
	de.mu.RLock()
	dashboard, ok := de.dashboards[dashboardID]
	de.mu.RUnlock()
	
	if !ok {
		return nil, fmt.Errorf("dashboard not found: %s", dashboardID)
	}
	
	template := &DashboardTemplate{
		ID:          fmt.Sprintf("tmpl_%d", time.Now().UnixNano()),
		Name:        templateName,
		Description: dashboard.Description,
		Panels:      dashboard.Panels,
		Variables:   dashboard.Variables,
		Version:     "1.0",
		Author:      dashboard.Owner,
		UpdatedAt:   time.Now(),
	}
	
	de.mu.Lock()
	defer de.mu.Unlock()
	
	de.templates[template.ID] = template
	return template, nil
}

// ApplyTemplate creates a dashboard from a template
func (de *DashboardEngine) ApplyTemplate(templateID, dashboardName, namespace string) (*Dashboard, error) {
	de.mu.RLock()
	template, ok := de.templates[templateID]
	de.mu.RUnlock()
	
	if !ok {
		return nil, fmt.Errorf("template not found: %s", templateID)
	}
	
	dashboard := de.CreateDashboard(dashboardName, namespace)
	
	// Copy panels from template
	for _, panel := range template.Panels {
		panelCopy := *panel
		de.AddPanel(dashboard.ID, &panelCopy)
	}
	
	// Copy variables from template
	for _, variable := range template.Variables {
		varCopy := *variable
		de.AddVariable(dashboard.ID, &varCopy)
	}
	
	return dashboard, nil
}

// ExportDashboard exports a dashboard as YAML
func (de *DashboardEngine) ExportDashboard(dashboardID string) (string, error) {
	de.mu.RLock()
	defer de.mu.RUnlock()
	
	dashboard, ok := de.dashboards[dashboardID]
	if !ok {
		return "", fmt.Errorf("dashboard not found: %s", dashboardID)
	}
	
	data, err := yaml.Marshal(dashboard)
	if err != nil {
		return "", fmt.Errorf("failed to marshal dashboard: %w", err)
	}
	
	return string(data), nil
}

// ImportDashboard imports a dashboard from YAML
func (de *DashboardEngine) ImportDashboard(yamlConfig, namespace string) (*Dashboard, error) {
	de.mu.Lock()
	defer de.mu.Unlock()
	
	dashboard := &Dashboard{}
	if err := yaml.Unmarshal([]byte(yamlConfig), dashboard); err != nil {
		return nil, fmt.Errorf("failed to unmarshal dashboard: %w", err)
	}

	// Validate the imported dashboard
	if err := dashboard.Validate(); err != nil {
		return nil, fmt.Errorf("invalid dashboard configuration: %w", err)
	}

	if len(dashboard.Panels) > de.config.MaxPanelsPerDashboard {
		return nil, fmt.Errorf("dashboard exceeds maximum panel limit: %d", de.config.MaxPanelsPerDashboard)
	}

	// Set system fields
	dashboard.ID = fmt.Sprintf("dash_%d", time.Now().UnixNano())
	dashboard.Namespace = namespace
	dashboard.CreatedAt = time.Now()
	dashboard.UpdatedAt = time.Now()
	dashboard.YAMLConfig = yamlConfig
	
	// Set default refresh interval if not provided
	if dashboard.RefreshInterval == 0 {
		dashboard.RefreshInterval = de.config.RefreshInterval
	}
	
	de.dashboards[dashboard.ID] = dashboard
	return dashboard, nil
}

// GetDashboardStats returns statistics about dashboards
func (de *DashboardEngine) GetDashboardStats() map[string]interface{} {
	de.mu.RLock()
	defer de.mu.RUnlock()
	
	totalPanels := 0
	for _, dashboard := range de.dashboards {
		totalPanels += len(dashboard.Panels)
	}
	
	return map[string]interface{}{
		"total_dashboards": len(de.dashboards),
		"total_panels":     totalPanels,
		"total_templates":  len(de.templates),
		"visualizations":   len(de.visualizations),
	}
}

// RegisterVisualization registers a custom visualization
func (de *DashboardEngine) RegisterVisualization(viz Visualization) {
	de.mu.Lock()
	defer de.mu.Unlock()
	de.visualizations = append(de.visualizations, viz)
}

// GetVisualization returns a visualization
func (de *DashboardEngine) GetVisualization(visID string) *Visualization {
	de.mu.RLock()
	defer de.mu.RUnlock()
	
	for _, vis := range de.visualizations {
		if vis.ID == visID {
			return &vis
		}
	}
	return nil
}
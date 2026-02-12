// Package statuspages provides status page generation and incident tracking.
package statuspages

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"
)

// Data represents the persistable state
type Data struct {
	Pages       map[string]*StatusPage        `json:"pages"`
	Components  map[string]*Component         `json:"components"`
	Incidents   map[string]*Incident          `json:"incidents"`
	Maintenance map[string]*MaintenanceWindow `json:"maintenance"`
}

// StatusPageGenerator generates and manages status pages
type StatusPageGenerator struct {
	config       Config
	pages        map[string]*StatusPage
	components   map[string]*Component
	incidents    map[string]*Incident
	maintenance  map[string]*MaintenanceWindow
	
	mu           sync.RWMutex
}

// Save persists the generator state to a file
func (spg *StatusPageGenerator) Save(filename string) error {
	spg.mu.RLock()
	defer spg.mu.RUnlock()

	data := Data{
		Pages:       spg.pages,
		Components:  spg.components,
		Incidents:   spg.incidents,
		Maintenance: spg.maintenance,
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// Load restores the generator state from a file
func (spg *StatusPageGenerator) Load(filename string) error {
	spg.mu.Lock()
	defer spg.mu.Unlock()

	file, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // New file will be created on save
		}
		return err
	}
	defer file.Close()

	var data Data
	if err := json.NewDecoder(file).Decode(&data); err != nil {
		return err
	}

	if data.Pages != nil {
		spg.pages = data.Pages
	}
	if data.Components != nil {
		spg.components = data.Components
	}
	if data.Incidents != nil {
		spg.incidents = data.Incidents
	}
	if data.Maintenance != nil {
		spg.maintenance = data.Maintenance
	}

	return nil
}

// Config configures the status page generator
type Config struct {
	Domain              string
	PublicPages         []string
	InternalPages       []string
	UpdateInterval      time.Duration
	IncidentRetention   time.Duration
	EnableEmailAlerts   bool
	EnableSlackAlerts   bool
	ThemeColor          string
}

// StatusPage represents a status page
type StatusPage struct {
	ID              string
	Name            string
	Description     string
	Domain          string
	IsPublic        bool
	
	// Status
	Status          string // "operational", "degraded", "major_outage"
	
	// Components
	Components      []*Component
	ComponentGroups []*ComponentGroup
	
	// Incidents
	ActiveIncidents []*Incident
	RecentIncidents []*Incident
	
	// Maintenance
	PlannedMaintenance []*MaintenanceWindow
	
	// Metadata
	CreatedAt       time.Time
	UpdatedAt       time.Time
	
	// Theme
	Theme           map[string]string
}

// Component represents a service component on the status page
type Component struct {
	ID              string
	Name            string
	Description     string
	
	// Status
	Status          string // "operational", "degraded", "partial_outage", "major_outage"
	StatusReason    string
	
	// Uptime
	Uptime24h       float64 // percentage
	Uptime7d        float64
	Uptime30d       float64
	
	// Metadata
	GroupID         string
	Order           int
	CreatedAt       time.Time
	UpdatedAt       time.Time
	
	// Monitoring
	MetricsURL      string
	DashboardURL    string
}

// ComponentGroup represents a group of related components
type ComponentGroup struct {
	ID          string
	Name        string
	Description string
	Components  []*Component
	Collapsed   bool
	Order       int
}

// Incident represents a service incident
type Incident struct {
	ID              string
	Name            string
	Description     string
	
	// Timeline
	CreatedAt       time.Time
	DetectedAt      time.Time
	StartedAt       time.Time
	ResolvedAt      *time.Time
	Duration        time.Duration
	
	// Status
	Status          string // "investigating", "identified", "monitoring", "resolved"
	
	// Impact
	AffectedComponents []string
	Severity        string // "minor", "major", "critical"
	
	// Updates
	Updates         []*IncidentUpdate
	
	// Notifications
	NotificationID  string
}

// IncidentUpdate represents an update to an incident
type IncidentUpdate struct {
	ID          string
	IncidentID  string
	Status      string
	Message     string
	CreatedAt   time.Time
	UpdatedBy   string
}

// MaintenanceWindow represents scheduled maintenance
type MaintenanceWindow struct {
	ID              string
	Name            string
	Description     string
	
	// Timeline
	ScheduledStart  time.Time
	ScheduledEnd    time.Time
	ActualStart     *time.Time
	ActualEnd       *time.Time
	
	// Status
	Status          string // "scheduled", "in_progress", "completed", "cancelled"
	
	// Impact
	AffectedComponents []string
	Reason          string
	
	// Notifications
	NotifyBefore    []time.Duration // [1h, 24h]
}

// IncidentNotification represents a notification about an incident
type IncidentNotification struct {
	ID              string
	IncidentID      string
	Type            string // "email", "slack", "pagerduty"
	Recipient       string
	Status          string
	SentAt          time.Time
	Error           string
}

// StatusPageMetrics tracks status page metrics
type StatusPageMetrics struct {
	TotalIncidents          int
	TotalResolved           int
	AverageResolutionTime   time.Duration
	MTTR                    time.Duration
	Uptime                  float64
	IncidentsBySeverity     map[string]int
	ComponentMTBF           map[string]time.Duration // Mean time between failures
}

// NewStatusPageGenerator creates a new status page generator
func NewStatusPageGenerator(config Config) *StatusPageGenerator {
	if config.UpdateInterval == 0 {
		config.UpdateInterval = 1 * time.Minute
	}
	
	if config.IncidentRetention == 0 {
		config.IncidentRetention = 30 * 24 * time.Hour
	}
	
	if config.ThemeColor == "" {
		config.ThemeColor = "#26a69a"
	}
	
	return &StatusPageGenerator{
		config:      config,
		pages:       make(map[string]*StatusPage),
		components:  make(map[string]*Component),
		incidents:   make(map[string]*Incident),
		maintenance: make(map[string]*MaintenanceWindow),
	}
}

// CreateStatusPage creates a new status page
func (spg *StatusPageGenerator) CreateStatusPage(name string, isPublic bool) *StatusPage {
	spg.mu.Lock()
	defer spg.mu.Unlock()
	
	page := &StatusPage{
		ID:              fmt.Sprintf("page_%d", time.Now().UnixNano()),
		Name:            name,
		IsPublic:        isPublic,
		Status:          "operational",
		Components:      []*Component{},
		ComponentGroups: []*ComponentGroup{},
		ActiveIncidents: []*Incident{},
		RecentIncidents: []*Incident{},
		PlannedMaintenance: []*MaintenanceWindow{},
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		Theme:           make(map[string]string),
	}
	
	spg.pages[page.ID] = page
	return page
}

// AddComponent adds a component to a status page
func (spg *StatusPageGenerator) AddComponent(pageID string, component *Component) error {
	spg.mu.Lock()
	defer spg.mu.Unlock()
	
	page, ok := spg.pages[pageID]
	if !ok {
		return fmt.Errorf("page not found: %s", pageID)
	}
	
	component.ID = fmt.Sprintf("comp_%d", time.Now().UnixNano())
	component.CreatedAt = time.Now()
	component.UpdatedAt = time.Now()
	
	page.Components = append(page.Components, component)
	spg.components[component.ID] = component
	
	return nil
}

// CreateIncident creates a new incident
func (spg *StatusPageGenerator) CreateIncident(pageID, name, description string, affectedComponents []string) (*Incident, error) {
	spg.mu.Lock()
	defer spg.mu.Unlock()
	
	_, ok := spg.pages[pageID]
	if !ok {
		return nil, fmt.Errorf("page not found: %s", pageID)
	}
	
	incident := &Incident{
		ID:                  fmt.Sprintf("inc_%d", time.Now().UnixNano()),
		Name:                name,
		Description:         description,
		CreatedAt:           time.Now(),
		DetectedAt:          time.Now(),
		StartedAt:           time.Now(),
		Status:              "investigating",
		AffectedComponents:  affectedComponents,
		Severity:            "major",
		Updates:             []*IncidentUpdate{},
	}
	
	spg.incidents[incident.ID] = incident
	
	// Update page status
	page := spg.pages[pageID]
	page.ActiveIncidents = append(page.ActiveIncidents, incident)
	page.Status = "degraded"
	page.UpdatedAt = time.Now()
	
	// Update affected components
	for _, compID := range affectedComponents {
		if comp, ok := spg.components[compID]; ok {
			comp.Status = "major_outage"
			comp.StatusReason = incident.Name
		}
	}
	
	return incident, nil
}

// UpdateIncidentStatus updates an incident status
func (spg *StatusPageGenerator) UpdateIncidentStatus(incidentID, status, message string) error {
	spg.mu.Lock()
	defer spg.mu.Unlock()
	
	incident, ok := spg.incidents[incidentID]
	if !ok {
		return fmt.Errorf("incident not found: %s", incidentID)
	}
	
	incident.Status = status
	
	// Add update
	update := &IncidentUpdate{
		ID:         fmt.Sprintf("upd_%d", time.Now().UnixNano()),
		IncidentID: incidentID,
		Status:     status,
		Message:    message,
		CreatedAt:  time.Now(),
	}
	
	incident.Updates = append(incident.Updates, update)
	
	// If resolved, update resolution time
	if status == "resolved" {
		now := time.Now()
		incident.ResolvedAt = &now
		incident.Duration = now.Sub(incident.StartedAt)
	}
	
	return nil
}

// ResolveIncident resolves an incident
func (spg *StatusPageGenerator) ResolveIncident(incidentID string) error {
	spg.mu.Lock()
	defer spg.mu.Unlock()
	
	incident, ok := spg.incidents[incidentID]
	if !ok {
		return fmt.Errorf("incident not found: %s", incidentID)
	}
	
	now := time.Now()
	incident.ResolvedAt = &now
	incident.Duration = now.Sub(incident.StartedAt)
	incident.Status = "resolved"
	
	// Update affected components
	for _, compID := range incident.AffectedComponents {
		if comp, ok := spg.components[compID]; ok {
			comp.Status = "operational"
			comp.StatusReason = ""
		}
	}
	
	return nil
}

// ScheduleMaintenance schedules a maintenance window
func (spg *StatusPageGenerator) ScheduleMaintenance(name string, start, end time.Time, components []string) *MaintenanceWindow {
	spg.mu.Lock()
	defer spg.mu.Unlock()
	
	maintenance := &MaintenanceWindow{
		ID:                 fmt.Sprintf("maint_%d", time.Now().UnixNano()),
		Name:               name,
		ScheduledStart:     start,
		ScheduledEnd:       end,
		Status:             "scheduled",
		AffectedComponents: components,
	}
	
	spg.maintenance[maintenance.ID] = maintenance
	
	// Update components
	for _, compID := range components {
		if comp, ok := spg.components[compID]; ok {
			comp.Status = "degraded"
		}
	}
	
	return maintenance
}

// GetIncidentTimeline returns timeline of incidents
func (spg *StatusPageGenerator) GetIncidentTimeline(pageID string, days int) []*Incident {
	spg.mu.RLock()
	defer spg.mu.RUnlock()
	
	page, ok := spg.pages[pageID]
	if !ok {
		return []*Incident{}
	}
	
	cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	incidents := []*Incident{}
	
	for _, incident := range page.RecentIncidents {
		if incident.CreatedAt.After(cutoff) {
			incidents = append(incidents, incident)
		}
	}
	
	// Sort by created date
	sort.Slice(incidents, func(i, j int) bool {
		return incidents[i].CreatedAt.After(incidents[j].CreatedAt)
	})
	
	return incidents
}

// GetStatusPageMetrics returns metrics for a status page
func (spg *StatusPageGenerator) GetStatusPageMetrics(pageID string) *StatusPageMetrics {
	spg.mu.RLock()
	defer spg.mu.RUnlock()
	
	page, ok := spg.pages[pageID]
	if !ok {
		return nil
	}
	
	metrics := &StatusPageMetrics{
		TotalIncidents:      len(page.RecentIncidents),
		IncidentsBySeverity: make(map[string]int),
		ComponentMTBF:       make(map[string]time.Duration),
	}
	
	// Calculate metrics
	totalResolutionTime := time.Duration(0)
	totalDowntime := time.Duration(0)
	
	// Consider last 30 days for uptime
	uptimeWindow := 30 * 24 * time.Hour
	cutoff := time.Now().Add(-uptimeWindow)
	
	for _, incident := range page.RecentIncidents {
		if incident.ResolvedAt != nil {
			totalResolutionTime += incident.Duration
			metrics.TotalResolved++
		}
		
		// Calculate downtime within the window
		if incident.ResolvedAt != nil && incident.ResolvedAt.After(cutoff) {
			start := incident.StartedAt
			if start.Before(cutoff) {
				start = cutoff
			}
			downtime := incident.ResolvedAt.Sub(start)
			if downtime > 0 {
				totalDowntime += downtime
			}
		}
		
		metrics.IncidentsBySeverity[incident.Severity]++
	}
	
	if metrics.TotalResolved > 0 {
		metrics.AverageResolutionTime = totalResolutionTime / time.Duration(metrics.TotalResolved)
		metrics.MTTR = metrics.AverageResolutionTime
	}
	
	// Calculate uptime
	totalTime := uptimeWindow
	if totalDowntime > totalTime {
		totalDowntime = totalTime
	}
	
	if totalTime > 0 {
		metrics.Uptime = (1.0 - (float64(totalDowntime) / float64(totalTime))) * 100.0
	} else {
		metrics.Uptime = 100.0
	}
	
	return metrics
}

// GetStatusPage returns a status page
func (spg *StatusPageGenerator) GetStatusPage(pageID string) *StatusPage {
	spg.mu.RLock()
	defer spg.mu.RUnlock()
	return spg.pages[pageID]
}

// ListPublicPages returns public status pages
func (spg *StatusPageGenerator) ListPublicPages() []*StatusPage {
	spg.mu.RLock()
	defer spg.mu.RUnlock()
	
	pages := []*StatusPage{}
	for _, page := range spg.pages {
		if page.IsPublic {
			pages = append(pages, page)
		}
	}
	
	return pages
}



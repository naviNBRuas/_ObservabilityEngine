package incidentmanager

import (
	"fmt"
	"sync"
	"time"
)

// IncidentManager coordinates incident response lifecycle
type IncidentManager struct {
	mu          sync.RWMutex
	config      *Config
	incidents   map[string]*Incident
	playbooks   map[string]*Playbook
	responders  map[string]*Responder
	timeline    []*TimelineEvent
}

type Config struct {
	// Add configuration fields here as needed
}

type Incident struct {
	ID               string
	Title            string
	Description      string
	Severity         Severity
	Status           IncidentStatus
	AffectedServices []string
	Commander        string
	Responders       []string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	ResolvedAt       *time.Time
	Timeline         []*TimelineEvent
	Metrics          *IncidentMetrics
	PostMortem       *PostMortem
	Tags             map[string]string
}

type Severity string

const (
	SeverityCritical Severity = "critical" // P1 - All hands on deck
	SeverityHigh     Severity = "high"     // P2 - Major impact
	SeverityMedium   Severity = "medium"   // P3 - Moderate impact
	SeverityLow      Severity = "low"      // P4 - Minor impact
)

type IncidentStatus string

const (
	StatusNew          IncidentStatus = "new"
	StatusInvestigating IncidentStatus = "investigating"
	StatusIdentified   IncidentStatus = "identified"
	StatusMonitoring   IncidentStatus = "monitoring"
	StatusResolved     IncidentStatus = "resolved"
	StatusClosed       IncidentStatus = "closed"
)

type TimelineEvent struct {
	Timestamp   time.Time
	Type        string
	User        string
	Description string
	Data        map[string]interface{}
}

type IncidentMetrics struct {
	TimeToDetect     time.Duration
	TimeToAcknowledge time.Duration
	TimeToMitigate   time.Duration
	TimeToResolve    time.Duration
	MTTR             time.Duration
}

type Playbook struct {
	ID          string
	Name        string
	Description string
	Triggers    []Trigger
	Steps       []PlaybookStep
	Tags        []string
}

type Trigger struct {
	Type      string
	Condition string
	Severity  Severity
}

type PlaybookStep struct {
	Order       int
	Description string
	Action      string
	Automated   bool
	Timeout     time.Duration
	OnSuccess   string
	OnFailure   string
}

type Responder struct {
	ID       string
	Name     string
	Email    string
	Phone    string
	Role     string
	OnCall   bool
	Skills   []string
}

type PostMortem struct {
	IncidentID      string
	Summary         string
	Timeline        []string
	RootCause       string
	ImpactAnalysis  string
	Lessons         []string
	ActionItems     []ActionItem
	Contributors    []string
	CreatedAt       time.Time
}

type ActionItem struct {
	Description string
	Owner       string
	DueDate     time.Time
	Status      string
	Priority    string
}

// NewIncidentManager creates a new incident manager
func NewIncidentManager(config *Config) *IncidentManager {
	return &IncidentManager{
		config:     config,
		incidents:  make(map[string]*Incident),
		playbooks:  make(map[string]*Playbook),
		responders: make(map[string]*Responder),
		timeline:   make([]*TimelineEvent, 0),
	}
}

// CreateIncident creates a new incident
func (im *IncidentManager) CreateIncident(title, description string, severity Severity, affectedServices []string) (*Incident, error) {
	im.mu.Lock()
	defer im.mu.Unlock()
	
	incident := &Incident{
		ID:               generateIncidentID(),
		Title:            title,
		Description:      description,
		Severity:         severity,
		Status:           StatusNew,
		AffectedServices: affectedServices,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
		Timeline:         make([]*TimelineEvent, 0),
		Metrics:          &IncidentMetrics{},
		Tags:             make(map[string]string),
	}
	
	im.incidents[incident.ID] = incident
	
	// Add creation event
	im.addTimelineEvent(incident, &TimelineEvent{
		Timestamp:   time.Now(),
		Type:        "created",
		Description: fmt.Sprintf("Incident created: %s", title),
	})
	
	// Auto-assign incident commander for critical incidents
	if severity == SeverityCritical {
		im.assignCommander(incident)
	}
	
	// Find matching playbooks
	im.executeMatchingPlaybooks(incident)
	
	return incident, nil
}

// AddUpdate adds a status update/comment to an incident
func (im *IncidentManager) AddUpdate(incidentID, user, message string) error {
	im.mu.Lock()
	defer im.mu.Unlock()

	incident, exists := im.incidents[incidentID]
	if !exists {
		return fmt.Errorf("incident not found: %s", incidentID)
	}

	im.addTimelineEvent(incident, &TimelineEvent{
		Timestamp:   time.Now(),
		Type:        "comment",
		User:        user,
		Description: message,
	})

	incident.UpdatedAt = time.Now()

	return nil
}

// UpdateStatus updates incident status
func (im *IncidentManager) UpdateStatus(incidentID string, status IncidentStatus, message string) error {
	im.mu.Lock()
	defer im.mu.Unlock()
	
	incident, exists := im.incidents[incidentID]
	if !exists {
		return fmt.Errorf("incident not found: %s", incidentID)
	}
	
	oldStatus := incident.Status
	incident.Status = status
	incident.UpdatedAt = time.Now()
	
	// Add status change event
	im.addTimelineEvent(incident, &TimelineEvent{
		Timestamp:   time.Now(),
		Type:        "status_change",
		Description: fmt.Sprintf("Status changed from %s to %s: %s", oldStatus, status, message),
	})
	
	// Calculate metrics
	im.calculateMetrics(incident)
	
	// Mark resolved
	if status == StatusResolved && incident.ResolvedAt == nil {
		now := time.Now()
		incident.ResolvedAt = &now
	}
	
	return nil
}

// AssignResponder assigns a responder to an incident
func (im *IncidentManager) AssignResponder(incidentID, responderID, role string) error {
	im.mu.Lock()
	defer im.mu.Unlock()
	
	incident, exists := im.incidents[incidentID]
	if !exists {
		return fmt.Errorf("incident not found")
	}
	
	responder, exists := im.responders[responderID]
	if !exists {
		return fmt.Errorf("responder not found")
	}
	
	incident.Responders = append(incident.Responders, responderID)
	
	if role == "commander" {
		incident.Commander = responderID
	}
	
	im.addTimelineEvent(incident, &TimelineEvent{
		Timestamp:   time.Now(),
		Type:        "assignment",
		Description: fmt.Sprintf("Assigned %s as %s", responder.Name, role),
	})
	
	return nil
}

// RunPlaybook executes a playbook for an incident
func (im *IncidentManager) RunPlaybook(incidentID, playbookID string) error {
	im.mu.RLock()
	incident := im.incidents[incidentID]
	playbook := im.playbooks[playbookID]
	im.mu.RUnlock()
	
	if incident == nil || playbook == nil {
		return fmt.Errorf("incident or playbook not found")
	}
	
	im.addTimelineEvent(incident, &TimelineEvent{
		Timestamp:   time.Now(),
		Type:        "playbook_start",
		Description: fmt.Sprintf("Started playbook: %s", playbook.Name),
	})
	
	// Execute playbook steps
	for _, step := range playbook.Steps {
		if step.Automated {
			im.executePlaybookStep(incident, step)
		}
	}
	
	return nil
}

// GeneratePostMortem creates a post-mortem document
func (im *IncidentManager) GeneratePostMortem(incidentID string) (*PostMortem, error) {
	im.mu.RLock()
	incident := im.incidents[incidentID]
	im.mu.RUnlock()
	
	if incident == nil {
		return nil, fmt.Errorf("incident not found")
	}
	
	if incident.Status != StatusResolved && incident.Status != StatusClosed {
		return nil, fmt.Errorf("incident must be resolved before generating post-mortem")
	}
	
	postMortem := &PostMortem{
		IncidentID:     incidentID,
		Summary:        im.generateSummary(incident),
		Timeline:       im.generateTimelineSummary(incident),
		ImpactAnalysis: im.generateImpactAnalysis(incident),
		CreatedAt:      time.Now(),
		ActionItems:    make([]ActionItem, 0),
	}
	
	incident.PostMortem = postMortem
	
	return postMortem, nil
}

// Helper methods

func (im *IncidentManager) addTimelineEvent(incident *Incident, event *TimelineEvent) {
	incident.Timeline = append(incident.Timeline, event)
	im.timeline = append(im.timeline, event)
}

func (im *IncidentManager) assignCommander(incident *Incident) {
	// Find available on-call responder
	for id, responder := range im.responders {
		if responder.OnCall && responder.Role == "incident_commander" {
			incident.Commander = id
			break
		}
	}
}

func (im *IncidentManager) executeMatchingPlaybooks(incident *Incident) {
	for _, playbook := range im.playbooks {
		for _, trigger := range playbook.Triggers {
			if trigger.Severity == incident.Severity {
				go im.RunPlaybook(incident.ID, playbook.ID)
				break
			}
		}
	}
}

func (im *IncidentManager) executePlaybookStep(incident *Incident, step PlaybookStep) {
	// Execute automated step
	im.addTimelineEvent(incident, &TimelineEvent{
		Timestamp:   time.Now(),
		Type:        "playbook_step",
		Description: fmt.Sprintf("Executed: %s", step.Description),
	})
}

func (im *IncidentManager) calculateMetrics(incident *Incident) {
	now := time.Now()
	
	// Time to detect (assuming first timeline event is detection)
	if len(incident.Timeline) > 0 {
		incident.Metrics.TimeToDetect = incident.Timeline[0].Timestamp.Sub(incident.CreatedAt)
	}
	
	// Time to resolve
	if incident.ResolvedAt != nil {
		incident.Metrics.TimeToResolve = incident.ResolvedAt.Sub(incident.CreatedAt)
		incident.Metrics.MTTR = incident.Metrics.TimeToResolve
	} else if incident.Status == StatusIdentified {
		incident.Metrics.TimeToMitigate = now.Sub(incident.CreatedAt)
	}
}

func (im *IncidentManager) generateSummary(incident *Incident) string {
	return fmt.Sprintf("Incident %s: %s - Duration: %v", 
		incident.ID, incident.Title, incident.Metrics.TimeToResolve)
}

func (im *IncidentManager) generateTimelineSummary(incident *Incident) []string {
	summary := make([]string, 0)
	for _, event := range incident.Timeline {
		summary = append(summary, fmt.Sprintf("%s: %s", 
			event.Timestamp.Format("15:04:05"), event.Description))
	}
	return summary
}

func (im *IncidentManager) generateImpactAnalysis(incident *Incident) string {
	return fmt.Sprintf("Affected services: %v, Severity: %s", 
		incident.AffectedServices, incident.Severity)
}

func generateIncidentID() string {
	return fmt.Sprintf("INC-%d", time.Now().UnixNano())
}

// RegisterPlaybook registers a runbook
func (im *IncidentManager) RegisterPlaybook(playbook *Playbook) {
	im.mu.Lock()
	defer im.mu.Unlock()
	im.playbooks[playbook.ID] = playbook
}

// RegisterResponder registers an incident responder
func (im *IncidentManager) RegisterResponder(responder *Responder) {
	im.mu.Lock()
	defer im.mu.Unlock()
	im.responders[responder.ID] = responder
}

// GetIncident retrieves an incident
func (im *IncidentManager) GetIncident(id string) (*Incident, error) {
	im.mu.RLock()
	defer im.mu.RUnlock()
	
	incident, exists := im.incidents[id]
	if !exists {
		return nil, fmt.Errorf("incident not found")
	}
	
	return incident, nil
}

// ListIncidents lists all incidents with optional filters
func (im *IncidentManager) ListIncidents(status IncidentStatus, severity Severity) []*Incident {
	im.mu.RLock()
	defer im.mu.RUnlock()
	
	result := make([]*Incident, 0)
	for _, incident := range im.incidents {
		if (status == "" || incident.Status == status) &&
			(severity == "" || incident.Severity == severity) {
			result = append(result, incident)
		}
	}
	
	return result
}

// GetStats returns incident statistics
func (im *IncidentManager) GetStats() map[string]interface{} {
	im.mu.RLock()
	defer im.mu.RUnlock()
	
	var totalMTTR time.Duration
	var resolvedCount int
	
	stats := map[string]interface{}{
		"total": len(im.incidents),
		"by_status": make(map[IncidentStatus]int),
		"by_severity": make(map[Severity]int),
	}
	
	for _, incident := range im.incidents {
		stats["by_status"].(map[IncidentStatus]int)[incident.Status]++
		stats["by_severity"].(map[Severity]int)[incident.Severity]++
		
		if incident.Status == StatusResolved && incident.Metrics.MTTR > 0 {
			totalMTTR += incident.Metrics.MTTR
			resolvedCount++
		}
	}
	
	if resolvedCount > 0 {
		stats["avg_mttr"] = totalMTTR / time.Duration(resolvedCount)
	}
	
	return stats
}

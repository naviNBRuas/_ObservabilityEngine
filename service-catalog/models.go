package catalog

import (
	"time"
)

// Config configures the service catalog
type Config struct {
	EnableAutoDiscovery   bool
	DiscoveryInterval     time.Duration
	RequiredMetadata      []string
	EnableSLOTracking     bool
	DefaultSLOTarget      float64
	EnableAlerts          bool
	OutdatedThresholdDays int
}

// Service represents a service in the catalog
type Service struct {
	ID               string
	Name             string
	Description      string
	Team             string
	Owner            string
	Type             string // "api", "worker", "database", "cache"
	Tier             string // "critical", "high", "medium", "low"
	Environment      string // "prod", "staging", "dev"
	Repository       string
	Documentation    string
	RunbookURL       string
	DashboardURL     string
	AlertingRules    string
	Language         string
	Framework        string
	Dependencies     []string // service IDs
	DeploymentType   string   // "kubernetes", "serverless", "vm"
	ReplicasMin      int
	ReplicasMax      int
	SLOTargets       map[string]float64 // "availability", "latency_p99"
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeprecatedAt     *time.Time
	Status           string // "active", "deprecated", "archived"
	HealthStatus     string // "healthy", "warning", "critical"
	Tags             map[string]string
	CustomAttributes map[string]interface{}
}

// Team represents a team owning services
type Team struct {
	ID            string
	Name          string
	Description   string
	SlackChannel  string
	PagerDutyTeam string
	Owner         string
	Services      []string // service IDs
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// ServiceDependency represents a dependency between services
type ServiceDependency struct {
	ID             string
	SourceService  string
	TargetService  string
	Type           string // "synchronous", "asynchronous"
	Protocol       string // "http", "grpc", "amqp"
	Critical       bool   // true if outage affects source
	CallsPerSecond int64
	LatencyP50     time.Duration
	LatencyP99     time.Duration
	ErrorRate      float64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ServiceLevelObjective (SLO) represents service level targets
type ServiceLevelObjective struct {
	ID                string
	ServiceID         string
	Name              string
	Metric            string // "availability", "latency", "error_rate"
	Target            float64
	Window            string // "monthly", "quarterly", "yearly"
	RemainingBudget   float64
	BudgetReset       time.Time
	WarningThreshold  float64
	CriticalThreshold float64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// DependencyGraph represents all service dependencies
type DependencyGraph struct {
	Services     map[string]*Service
	Dependencies []ServiceDependency
	CriticalPath []string
	Clusters     map[string][]string // Strongly connected components
}

// ServiceMetrics tracks service metrics
type ServiceMetrics struct {
	ServiceID      string
	Timestamp      time.Time
	Availability   float64
	ErrorRate      float64
	LatencyP50     time.Duration
	LatencyP95     time.Duration
	LatencyP99     time.Duration
	RequestsPerSec int64
	ErrorCount     int64
	PanicCount     int64
}

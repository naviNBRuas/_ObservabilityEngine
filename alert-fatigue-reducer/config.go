package reducer

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Reducer          ReducerConfig          `yaml:"reducer"`
	Ingestion        IngestionConfig        `yaml:"ingestion"`
	Deduplication    DeduplicationConfig    `yaml:"deduplication"`
	Correlation      CorrelationConfig      `yaml:"correlation"`
	AnomalyDetection AnomalyDetectionConfig `yaml:"anomaly_detection"`
	Priority         PriorityConfig         `yaml:"priority"`
	Routing          RoutingConfig          `yaml:"routing"`
	Suppression      SuppressionConfig      `yaml:"suppression"`
	Enrichment       EnrichmentConfig       `yaml:"enrichment"`
	Feedback         FeedbackConfig         `yaml:"feedback"`
	Integrations     IntegrationsConfig     `yaml:"integrations"`
	Monitoring       MonitoringConfig       `yaml:"monitoring"`
	Logging          LoggingConfig          `yaml:"logging"`
}

type ReducerConfig struct {
	Enabled bool         `yaml:"enabled"`
	Server  ServerConfig `yaml:"server"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}

type IngestionConfig struct {
	Sources       []SourceConfig `yaml:"sources"`
	BufferSize    int            `yaml:"buffer_size"`
	BatchSize     int            `yaml:"batch_size"`
	FlushInterval time.Duration  `yaml:"flush_interval"`
}

type SourceConfig struct {
	Type         string `yaml:"type"`
	URL          string `yaml:"url,omitempty"`
	PollInterval string `yaml:"poll_interval,omitempty"`
	Port         int    `yaml:"port,omitempty"`
	Path         string `yaml:"path,omitempty"`
	APIKey       string `yaml:"api_key,omitempty"`
}

type DeduplicationConfig struct {
	Enabled             bool          `yaml:"enabled"`
	Window              time.Duration `yaml:"window"`
	SimilarityThreshold float64       `yaml:"similarity_threshold"`
	FingerprintFields   []string      `yaml:"fingerprint_fields"`
	Strategy            string        `yaml:"strategy"`
}

type CorrelationConfig struct {
	Enabled      bool                  `yaml:"enabled"`
	Window       time.Duration         `yaml:"window"`
	MaxGroupSize int                   `yaml:"max_group_size"`
	Strategies   []CorrelationStrategy `yaml:"strategies"`
}

type CorrelationStrategy struct {
	Name                 string        `yaml:"name"`
	Type                 string        `yaml:"type"`
	Enabled              bool          `yaml:"enabled"`
	MaxDistance          int           `yaml:"max_distance,omitempty"`
	Weight               float64       `yaml:"weight"`
	TimeWindow           time.Duration `yaml:"time_window,omitempty"`
	CorrelationThreshold float64       `yaml:"correlation_threshold,omitempty"`
}

type AnomalyDetectionConfig struct {
	Enabled bool `yaml:"enabled"`
}

type PriorityConfig struct {
	Enabled        bool              `yaml:"enabled"`
	Factors        PriorityFactors   `yaml:"factors"`
	SeverityScores map[string]int    `yaml:"severity_scores"`
	BusinessImpact map[string]int    `yaml:"business_impact"`
}

type PriorityFactors struct {
	SeverityWeight       float64 `yaml:"severity_weight"`
	BusinessImpactWeight float64 `yaml:"business_impact_weight"`
	FrequencyWeight      float64 `yaml:"frequency_weight"`
	DurationWeight       float64 `yaml:"duration_weight"`
	UserImpactWeight     float64 `yaml:"user_impact_weight"`
}

type RoutingConfig struct {
	DefaultDestination string        `yaml:"default_destination"`
	Rules              []RoutingRule `yaml:"rules"`
	Escalation         EscalationConfig `yaml:"escalation"`
}

type RoutingRule struct {
	Name          string                 `yaml:"name"`
	Match         map[string]interface{} `yaml:"match"`
	Destination   string                 `yaml:"destination"`
	EscalateAfter time.Duration          `yaml:"escalate_after,omitempty"`
	Priority      int                    `yaml:"priority"`
}

type EscalationConfig struct {
	Enabled bool              `yaml:"enabled"`
	Levels  []EscalationLevel `yaml:"levels"`
}

type EscalationLevel struct {
	Destination string        `yaml:"destination"`
	Timeout     time.Duration `yaml:"timeout"`
}

type SuppressionConfig struct {
	MaintenanceWindows []MaintenanceWindow `yaml:"maintenance_windows"`
	KnownIssues        []KnownIssue        `yaml:"known_issues"`
	RateLimiting       RateLimitingConfig  `yaml:"rate_limiting"`
}

type MaintenanceWindow struct {
	Name             string        `yaml:"name"`
	Schedule         string        `yaml:"schedule"`
	Duration         time.Duration `yaml:"duration"`
	SuppressAll      bool          `yaml:"suppress_all"`
	SuppressServices []string      `yaml:"suppress_services"`
}

type KnownIssue struct {
	Alertname string    `yaml:"alertname"`
	Service   string    `yaml:"service"`
	Reason    string    `yaml:"reason"`
	Expires   time.Time `yaml:"expires"`
}

type RateLimitingConfig struct {
	Enabled             bool          `yaml:"enabled"`
	MaxAlertsPerService int           `yaml:"max_alerts_per_service"`
	Window              time.Duration `yaml:"window"`
	Action              string        `yaml:"action"`
}

type EnrichmentConfig struct {
	Enabled bool `yaml:"enabled"`
}

type FeedbackConfig struct {
	Enabled bool `yaml:"enabled"`
}

type IntegrationsConfig struct {
	Slack SlackConfig `yaml:"slack"`
}

type SlackConfig struct {
	Enabled        bool   `yaml:"enabled"`
	WebhookURL     string `yaml:"webhook_url"`
	DefaultChannel string `yaml:"default_channel"`
}

type MonitoringConfig struct {
	Enabled bool `yaml:"enabled"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}
	return &config, nil
}
package cardinality

import (
	"time"
)

// Config holds controller configuration
type Config struct {
	Controller ControllerConfig `yaml:"controller" json:"controller"`
	Tracking   TrackingConfig   `yaml:"tracking" json:"tracking"`
	Policies   PoliciesConfig   `yaml:"policies" json:"policies"`
	Mitigation MitigationConfig `yaml:"mitigation" json:"mitigation"`
}

type ControllerConfig struct {
	Enabled       bool          `yaml:"enabled" json:"enabled"`
	CheckInterval time.Duration `yaml:"check_interval" json:"check_interval"`
	Server        ServerConfig  `yaml:"server" json:"server"`
}

type ServerConfig struct {
	Port int    `yaml:"port" json:"port"`
	Host string `yaml:"host" json:"host"`
}

type TrackingConfig struct {
	Window         time.Duration `yaml:"window" json:"window"`
	Retention      time.Duration `yaml:"retention" json:"retention"`
	UpdateInterval time.Duration `yaml:"update_interval" json:"update_interval"`
	Backend        string        `yaml:"backend" json:"backend"`
	Endpoint       string        `yaml:"endpoint" json:"endpoint"`
}

type PoliciesConfig struct {
	GlobalLimit    int            `yaml:"global_limit" json:"global_limit"`
	PerMetricLimit int            `yaml:"per_metric_limit" json:"per_metric_limit"`
	PerLabelLimit  int            `yaml:"per_label_limit" json:"per_label_limit"`
	ServiceLimits  []ServiceLimit `yaml:"service_limits" json:"service_limits"`
}

type ServiceLimit struct {
	Service string `yaml:"service" json:"service"`
	Limit   int    `yaml:"limit" json:"limit"`
}

type MitigationConfig struct {
	AutoMitigation bool                 `yaml:"auto_mitigation" json:"auto_mitigation"`
	Strategies     []MitigationStrategy `yaml:"strategies" json:"strategies"`
	LabelRules     []LabelRule          `yaml:"label_rules" json:"label_rules"`
	MetricRules    []MetricRule         `yaml:"metric_rules" json:"metric_rules"`
}

type MitigationStrategy struct {
	Name      string `yaml:"name" json:"name"`
	Enabled   bool   `yaml:"enabled" json:"enabled"`
	Threshold int    `yaml:"threshold" json:"threshold"`
	Action    string `yaml:"action" json:"action"`
	Priority  int    `yaml:"priority" json:"priority"`
}

type LabelRule struct {
	Label    string `yaml:"label" json:"label"`
	Action   string `yaml:"action" json:"action"`
	Method   string `yaml:"method" json:"method"`
	Buckets  int    `yaml:"buckets" json:"buckets"`
	Priority int    `yaml:"priority" json:"priority"`
}

type MetricRule struct {
	Pattern        string `yaml:"pattern" json:"pattern"`
	MaxCardinality int    `yaml:"max_cardinality" json:"max_cardinality"`
	Mitigation     string `yaml:"mitigation" json:"mitigation"`
}

// MetricInfo tracks a metric's cardinality
type MetricInfo struct {
	Name           string              `json:"name"`
	Labels         map[string][]string `json:"labels"` // label_name -> unique values
	Cardinality    int                 `json:"cardinality"`
	LastSeen       time.Time           `json:"last_seen"`
	PruningApplied bool                `json:"pruning_applied"`
	OriginalCard   int                 `json:"original_cardinality"`
	DroppedLabels  []string            `json:"dropped_labels"`
}

// Stats tracks controller statistics
type Stats struct {
	TotalMetrics      int       `json:"total_metrics"`
	TotalCardinality  int       `json:"total_cardinality"`
	PrunedCardinality int       `json:"pruned_cardinality"`
	CostReduction     float64   `json:"cost_reduction"`
	LastCheckTime     time.Time `json:"last_check_time"`
}

// PruningRule and AggregationRule are kept for internal logic mapping if needed,
// but ideally we should transition to new rules. 
// For now, I will remove them to force me to update the controller.
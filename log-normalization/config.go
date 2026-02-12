package lognormalization

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Input           InputConfig           `yaml:"input"`
	Parser          ParserConfig          `yaml:"parser"`
	Schema          SchemaConfig          `yaml:"schema"`
	Transformations []TransformationConfig `yaml:"transformations"`
	Enrichment      EnrichmentConfig      `yaml:"enrichment"`
	Output          OutputConfig          `yaml:"output"`
	Monitoring      MonitoringConfig      `yaml:"monitoring"`
	Logging         LoggingConfig         `yaml:"logging"`
}

type InputConfig struct {
	Type          string `yaml:"type"`
	Path          string `yaml:"path"`
	Format        string `yaml:"format"`
	Follow        bool   `yaml:"follow"`
	StartPosition string `yaml:"start_position"`
	Host          string `yaml:"host"`
	Port          int    `yaml:"port"`
	BufferSize    int    `yaml:"buffer_size"`
	BatchSize     int    `yaml:"batch_size"`
}

type ParserConfig struct {
	Type            string `yaml:"type"`
	TimestampField  string `yaml:"timestamp_field"`
	MessageField    string `yaml:"message_field"`
	FlattenNested   bool   `yaml:"flatten_nested"`
	MaxDepth        int    `yaml:"max_depth"`
	Format          string `yaml:"format"`
	Pattern         string `yaml:"pattern"`
	TimestampFormat string `yaml:"timestamp_format"`
}

type SchemaConfig struct {
	RequiredFields []string                  `yaml:"required_fields"`
	FieldTypes     map[string]string         `yaml:"field_types"`
	Validators     map[string]ValidatorConfig `yaml:"validators"`
}

type ValidatorConfig struct {
	AllowedValues []string `yaml:"allowed_values"`
	Min           *float64 `yaml:"min"`
	Max           *float64 `yaml:"max"`
}

type TransformationConfig struct {
	Type        string `yaml:"type"`
	From        string `yaml:"from"`
	To          string `yaml:"to"`
	Field       string `yaml:"field"`
	ToType      string `yaml:"to_type"`
	Pattern     string `yaml:"pattern"`
	Replacement string `yaml:"replacement"`
	Value       string `yaml:"value"`
	InputFormat string `yaml:"input_format"`
	OutputFormat string `yaml:"output_format"`
}

type EnrichmentConfig struct {
	Enabled      bool              `yaml:"enabled"`
	StaticFields map[string]string `yaml:"static_fields"`
	GeoIP        GeoIPConfig       `yaml:"geoip"`
	UserAgent    UserAgentConfig   `yaml:"user_agent"`
}

type GeoIPConfig struct {
	Enabled     bool   `yaml:"enabled"`
	SourceField string `yaml:"source_field"`
	TargetField string `yaml:"target_field"`
	Database    string `yaml:"database"`
}

type UserAgentConfig struct {
	Enabled     bool   `yaml:"enabled"`
	SourceField string `yaml:"source_field"`
	TargetField string `yaml:"target_field"`
}

type OutputConfig struct {
	Type          string   `yaml:"type"`
	Endpoint      string   `yaml:"endpoint"`
	Index         string   `yaml:"index"`
	BulkSize      int      `yaml:"bulk_size"`
	FlushInterval string   `yaml:"flush_interval"`
	Brokers       []string `yaml:"brokers"`
	Topic         string   `yaml:"topic"`
	Path          string   `yaml:"path"`
	Timeout       string   `yaml:"timeout"`
	MaxRetries    int      `yaml:"max_retries"`
	RetryDelay    string   `yaml:"retry_delay"`
}

type MonitoringConfig struct {
	Enabled             bool `yaml:"enabled"`
	MetricsPort         int  `yaml:"metrics_port"`
	TrackProcessingTime bool `yaml:"track_processing_time"`
	TrackErrorRate      bool `yaml:"track_error_rate"`
	TrackThroughput     bool `yaml:"track_throughput"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

// LoadConfig reads configuration from a file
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

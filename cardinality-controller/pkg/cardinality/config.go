package cardinality

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Controller: ControllerConfig{
			Enabled:       true,
			CheckInterval: 1 * time.Minute,
			Server: ServerConfig{
				Port: 8080,
				Host: "0.0.0.0",
			},
		},
		Policies: PoliciesConfig{
			GlobalLimit:    1000000,
			PerMetricLimit: 10000,
			PerLabelLimit:  1000,
		},
		Mitigation: MitigationConfig{
			AutoMitigation: true,
		},
	}
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	config := DefaultConfig()
	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return config, nil
}
// Package config loads and validates the server configuration (YAML).
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config is the single-node server configuration.
// Cluster settings are added in Phase 5.
type Config struct {
	APIListen    string `yaml:"api_listen"`
	DataDir      string `yaml:"data_dir"`
	Region       string `yaml:"region"`
	SmallFileMax int64  `yaml:"small_file_max"` // bytes; see ADR 0013
}

// Default returns the defaults used when a field is omitted.
func Default() Config {
	return Config{
		APIListen:    "0.0.0.0:8000",
		DataDir:      "./data",
		Region:       "us-east-1",
		SmallFileMax: 262144,
	}
}

// Load reads a YAML file over the defaults and validates the result.
// An empty path returns the defaults.
func Load(path string) (Config, error) {
	cfg := Default()
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return cfg, fmt.Errorf("read config: %w", err)
		}
		if err := yaml.Unmarshal(b, &cfg); err != nil {
			return cfg, fmt.Errorf("parse config: %w", err)
		}
	}
	return cfg, cfg.Validate()
}

// Validate reports the first invalid field.
func (c Config) Validate() error {
	switch {
	case c.APIListen == "":
		return fmt.Errorf("api_listen must not be empty")
	case c.DataDir == "":
		return fmt.Errorf("data_dir must not be empty")
	case c.SmallFileMax < 0:
		return fmt.Errorf("small_file_max must not be negative")
	}
	return nil
}

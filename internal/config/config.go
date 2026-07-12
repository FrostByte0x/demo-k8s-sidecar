// Config is shared between the side car and the API
package config

import (
	"encoding/json"
	"os"
	"sync/atomic"
)

// Config is the configuration of the API.
//
// The name shows the source of the config.
//
// The version decides which API is served.
//
// # The allowed IPs list could be injected in a middleware to control inbound or outbound traffic
//
// ExperimentalFeatureFlagEnabled controls whether we allow calls of experimental features
type Config struct {
	Name                           string   `json:"name"`                         // The name of the config identifies its origin: .env, default, dynamic from ConfigMap
	ApiVersion                     int      `json:"api_version"`                  // The API version to serve
	AllowedIPs                     []string `json:"allowed_ipv4_addresses"`       // The list of IPv4 addresses allowed for inbound or outbound access. This slice can grow!
	ExperimentalFeatureFlagEnabled bool     `json:"experimental_feature_enabled"` // If enabled, allow experimental features
}

// ConfigStore controls access to the Config (read and write)
type ConfigStore struct {
	config atomic.Pointer[Config]
}

// Set will update the config
func (s *ConfigStore) Set(c *Config) {
	s.config.Store(c)
}

// Get will return the config and its values
func (s *ConfigStore) Get() *Config {
	return s.config.Load()
}

func LoadConfigFromFile(path string) (*Config, error) {
	fileContent, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config Config
	if err := json.Unmarshal(fileContent, &config); err != nil {
		return nil, err
	}
	return &config, nil
}

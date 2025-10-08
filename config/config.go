package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	// Server
	Port           string   `json:"port"`
	Local          bool     `json:"local"`
	Environment    string   `json:"environment"`
	AllowedOrigins []string `json:"allowed_origins"`
	DisableSignup  bool     `json:"disable_signup"`

	// Database
	DBHost               string `json:"db_host"`
	DBInstanceConnection string `json:"db_instance_connection"`
	DBName               string `json:"db_name"`
	DBUsernameSecret     string `json:"db_username_secret"`
	DBPasswordSecret     string `json:"db_password_secret"`

	// GCP/Firebase
	GCPProjectID string `json:"gcp_project_id"`

	// External APIs
	OpenAIAPIKeySecret string `json:"openai_api_key_secret"`
}

func Load(configPath string) (*Config, error) {
	// Default config path if not provided
	if configPath == "" {
		configPath = "config.json"
	}

	// Check if config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file not found: %s", configPath)
	}

	// Read config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse JSON
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}

	return &config, nil
}

func (c *Config) Validate() error {
	if c.Port == "" {
		return fmt.Errorf("port is required")
	}
	if c.Local {
		if c.DBHost == "" {
			return fmt.Errorf("db_host is required when running locally")
		}
	} else {
		if c.DBInstanceConnection == "" {
			return fmt.Errorf("db_instance_connection is required when running in cloud environments")
		}
	}
	if c.DBName == "" {
		return fmt.Errorf("db_name is required")
	}
	if c.DBUsernameSecret == "" {
		return fmt.Errorf("db_username_secret is required")
	}
	if c.DBPasswordSecret == "" {
		return fmt.Errorf("db_password_secret is required")
	}
	if c.GCPProjectID == "" {
		return fmt.Errorf("gcp_project_id is required")
	}
	return nil
}

// GetCORSConfig returns a CORSConfig instance from this config
func (c *Config) GetCORSConfig() *CORSConfig {
	return NewCORSConfig(c.AllowedOrigins)
}

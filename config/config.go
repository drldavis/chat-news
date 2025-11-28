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

	// Stripe
	Stripe StripeConfig `json:"stripe"`
}

type StripeConfig struct {
	SecretName           string                     `json:"secret_name"`
	SecretKey            string                     `json:"secret_key"`
	PublishableKey       string                     `json:"publishable_key"`
	WebhookSigningSecret string                     `json:"webhook_signing_secret"`
	PriceIDs             map[string]string          `json:"price_ids"`
	UsageCaps            map[string]StripeUsageCaps `json:"usage_caps"`
}

type StripeUsageCaps struct {
	UnlimitedFeed      bool `json:"unlimited_feed"`
	ArticlesPerDay     int  `json:"articles_per_day"`
	ChatRequestsPerDay int  `json:"chat_requests_per_day"`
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
	if err := c.validateStripe(); err != nil {
		return err
	}
	return nil
}

func (c *Config) validateStripe() error {
	if c.Stripe.PriceIDs == nil {
		return fmt.Errorf("stripe.price_ids must be configured")
	}
	for _, tier := range []string{"free", "paid"} {
		if _, ok := c.Stripe.PriceIDs[tier]; !ok {
			return fmt.Errorf("stripe.price_ids must include %s tier", tier)
		}
	}

	if c.Stripe.UsageCaps == nil {
		return fmt.Errorf("stripe.usage_caps must be configured")
	}
	for _, tier := range []string{"free", "paid"} {
		caps, ok := c.Stripe.UsageCaps[tier]
		if !ok {
			return fmt.Errorf("stripe.usage_caps must include %s tier", tier)
		}
		if caps.ArticlesPerDay <= 0 {
			return fmt.Errorf("stripe.usage_caps.%s.articles_per_day must be greater than 0", tier)
		}
		if caps.ChatRequestsPerDay <= 0 {
			return fmt.Errorf("stripe.usage_caps.%s.chat_requests_per_day must be greater than 0", tier)
		}
	}

	if c.Stripe.SecretName == "" {
		if !c.Local {
			return fmt.Errorf("stripe.secret_name is required when running in cloud environments")
		}
		if c.Stripe.SecretKey == "" {
			return fmt.Errorf("stripe.secret_key is required when running locally without stripe.secret_name")
		}
		if c.Stripe.PublishableKey == "" {
			return fmt.Errorf("stripe.publishable_key is required when running locally without stripe.secret_name")
		}
		if c.Stripe.WebhookSigningSecret == "" {
			return fmt.Errorf("stripe.webhook_signing_secret is required when running locally without stripe.secret_name")
		}
	}

	return nil
}

// GetCORSConfig returns a CORSConfig instance from this config
func (c *Config) GetCORSConfig() *CORSConfig {
	return NewCORSConfig(c.AllowedOrigins)
}

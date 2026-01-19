// Package config provides configuration management for the Docker Auto-Update system.
// It supports YAML configuration files, environment variables, and sensible defaults.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

// Config represents the global configuration for the auto-update system
type Config struct {
	// UpdateInterval is how often to check for updates
	UpdateInterval time.Duration `mapstructure:"update_interval"`

	// CleanupOldImages removes old images after successful updates
	CleanupOldImages bool `mapstructure:"cleanup_old_images"`

	// RollbackOnFailure automatically rolls back if health check fails
	RollbackOnFailure bool `mapstructure:"rollback_on_failure"`

	// LabelPrefix is the prefix for all container labels
	LabelPrefix string `mapstructure:"label_prefix"`

	// Hosts contains Docker host configurations
	Hosts []HostConfig `mapstructure:"hosts"`

	// Registries contains registry configurations
	Registries []RegistryConfig `mapstructure:"registries"`

	// Notifications contains notification channel configurations
	Notifications []NotificationConfig `mapstructure:"notifications"`

	// DefaultPolicy is applied when container labels are not present
	DefaultPolicy DefaultPolicyConfig `mapstructure:"default_policy"`

	// API contains API server configuration
	API APIConfig `mapstructure:"api"`

	// Database contains database configuration
	Database DatabaseConfig `mapstructure:"database"`

	// Logging contains logging configuration
	Logging LoggingConfig `mapstructure:"logging"`
}

// HostConfig represents a Docker host configuration
type HostConfig struct {
	Name    string `mapstructure:"name"`
	Type    string `mapstructure:"type"` // "socket" or "tcp"
	Path    string `mapstructure:"path"` // For socket type
	Address string `mapstructure:"address"` // For tcp type
	TLS     bool   `mapstructure:"tls"`
	CertDir string `mapstructure:"cert_dir"`
}

// RegistryConfig represents a container registry configuration
type RegistryConfig struct {
	Name string     `mapstructure:"name"`
	Type string     `mapstructure:"type"` // "dockerhub", "private", "gcr", "ecr", "ghcr"
	URL  string     `mapstructure:"url"`
	Auth AuthConfig `mapstructure:"auth"`
}

// AuthConfig represents authentication configuration for registries
type AuthConfig struct {
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Token    string `mapstructure:"token"`
}

// NotificationConfig represents a notification channel configuration
type NotificationConfig struct {
	Type       string            `mapstructure:"type"` // "slack", "email", "webhook", "discord", "telegram"
	WebhookURL string            `mapstructure:"webhook_url"`
	URL        string            `mapstructure:"url"`
	Events     []string          `mapstructure:"events"`
	Levels     []string          `mapstructure:"levels"`
	Headers    map[string]string `mapstructure:"headers"`
	Timeout    time.Duration     `mapstructure:"timeout"`
	Retry      RetryConfig       `mapstructure:"retry"`
	Signature  SignatureConfig   `mapstructure:"signature"`
	// Email specific
	SMTPServer string   `mapstructure:"smtp_server"`
	SMTPPort   int      `mapstructure:"smtp_port"`
	Recipients []string `mapstructure:"recipients"`
	From       string   `mapstructure:"from"`
}

// RetryConfig represents retry configuration for notifications
type RetryConfig struct {
	MaxAttempts  int           `mapstructure:"max_attempts"`
	Backoff      string        `mapstructure:"backoff"` // "exponential", "linear", "constant"
	InitialDelay time.Duration `mapstructure:"initial_delay"`
}

// SignatureConfig represents HMAC signature configuration for webhooks
type SignatureConfig struct {
	Enabled   bool   `mapstructure:"enabled"`
	Secret    string `mapstructure:"secret"`
	Algorithm string `mapstructure:"algorithm"` // "hmac-sha256", "hmac-sha512"
}

// DefaultPolicyConfig represents the default policy when labels are not present
type DefaultPolicyConfig struct {
	UpdateMode        string `mapstructure:"update_mode"` // "auto", "notify", "manual"
	VersionConstraint string `mapstructure:"version_constraint"`
	RollbackEnable    bool   `mapstructure:"rollback_enable"`
}

// APIConfig represents API server configuration
type APIConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Type string `mapstructure:"type"` // "sqlite", "postgres"
	Path string `mapstructure:"path"` // For sqlite
	DSN  string `mapstructure:"dsn"`  // For postgres
}

// LoggingConfig represents logging configuration
type LoggingConfig struct {
	Level  string `mapstructure:"level"` // "debug", "info", "warn", "error"
	Format string `mapstructure:"format"` // "text", "json"
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		UpdateInterval:    1 * time.Hour,
		CleanupOldImages:  true,
		RollbackOnFailure: true,
		LabelPrefix:       "docker.auto-update",
		Hosts: []HostConfig{
			{
				Name: "local",
				Type: "socket",
				Path: "/var/run/docker.sock",
			},
		},
		DefaultPolicy: DefaultPolicyConfig{
			UpdateMode:        "notify",
			VersionConstraint: "latest",
			RollbackEnable:    true,
		},
		API: APIConfig{
			Host: "0.0.0.0",
			Port: 8080,
		},
		Database: DatabaseConfig{
			Type: "sqlite",
			Path: "./data/dockup.db",
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
		},
	}
}

// Load reads configuration from file and environment variables
func Load(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	v := viper.New()
	v.SetConfigType("yaml")

	// Set default values
	v.SetDefault("update_interval", cfg.UpdateInterval)
	v.SetDefault("cleanup_old_images", cfg.CleanupOldImages)
	v.SetDefault("rollback_on_failure", cfg.RollbackOnFailure)
	v.SetDefault("label_prefix", cfg.LabelPrefix)
	v.SetDefault("api.host", cfg.API.Host)
	v.SetDefault("api.port", cfg.API.Port)
	v.SetDefault("database.type", cfg.Database.Type)
	v.SetDefault("database.path", cfg.Database.Path)
	v.SetDefault("logging.level", cfg.Logging.Level)
	v.SetDefault("logging.format", cfg.Logging.Format)
	v.SetDefault("default_policy.update_mode", cfg.DefaultPolicy.UpdateMode)
	v.SetDefault("default_policy.version_constraint", cfg.DefaultPolicy.VersionConstraint)
	v.SetDefault("default_policy.rollback_enable", cfg.DefaultPolicy.RollbackEnable)

	// Enable environment variable overrides
	v.SetEnvPrefix("DOCKUP")
	v.AutomaticEnv()

	// If config path is provided, read from file
	if configPath != "" {
		v.SetConfigFile(configPath)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	} else {
		// Look for config in default locations
		v.SetConfigName("config")
		v.AddConfigPath(".")
		v.AddConfigPath("./config")
		v.AddConfigPath("/etc/dockup")
		home, _ := os.UserHomeDir()
		if home != "" {
			v.AddConfigPath(filepath.Join(home, ".dockup"))
		}

		// Ignore error if config file not found - use defaults
		_ = v.ReadInConfig()
	}

	// Unmarshal config
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Expand environment variables in sensitive fields
	cfg.expandEnvVars()

	return cfg, nil
}

// expandEnvVars expands environment variables in sensitive configuration fields
func (c *Config) expandEnvVars() {
	for i := range c.Registries {
		c.Registries[i].Auth.Username = os.ExpandEnv(c.Registries[i].Auth.Username)
		c.Registries[i].Auth.Password = os.ExpandEnv(c.Registries[i].Auth.Password)
		c.Registries[i].Auth.Token = os.ExpandEnv(c.Registries[i].Auth.Token)
	}

	for i := range c.Notifications {
		c.Notifications[i].WebhookURL = os.ExpandEnv(c.Notifications[i].WebhookURL)
		c.Notifications[i].URL = os.ExpandEnv(c.Notifications[i].URL)
		c.Notifications[i].Signature.Secret = os.ExpandEnv(c.Notifications[i].Signature.Secret)
		for k, v := range c.Notifications[i].Headers {
			c.Notifications[i].Headers[k] = os.ExpandEnv(v)
		}
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.UpdateInterval < time.Minute {
		return fmt.Errorf("update_interval must be at least 1 minute")
	}

	if len(c.Hosts) == 0 {
		return fmt.Errorf("at least one host must be configured")
	}

	for i, host := range c.Hosts {
		if host.Name == "" {
			return fmt.Errorf("host[%d].name is required", i)
		}
		if host.Type != "socket" && host.Type != "tcp" {
			return fmt.Errorf("host[%d].type must be 'socket' or 'tcp'", i)
		}
		if host.Type == "socket" && host.Path == "" {
			return fmt.Errorf("host[%d].path is required for socket type", i)
		}
		if host.Type == "tcp" && host.Address == "" {
			return fmt.Errorf("host[%d].address is required for tcp type", i)
		}
	}

	validUpdateModes := map[string]bool{"auto": true, "notify": true, "manual": true}
	if !validUpdateModes[c.DefaultPolicy.UpdateMode] {
		return fmt.Errorf("default_policy.update_mode must be 'auto', 'notify', or 'manual'")
	}

	return nil
}

// GetRegistry returns a registry configuration by name
func (c *Config) GetRegistry(name string) *RegistryConfig {
	for i := range c.Registries {
		if c.Registries[i].Name == name {
			return &c.Registries[i]
		}
	}
	return nil
}

// GetHost returns a host configuration by name
func (c *Config) GetHost(name string) *HostConfig {
	for i := range c.Hosts {
		if c.Hosts[i].Name == name {
			return &c.Hosts[i]
		}
	}
	return nil
}

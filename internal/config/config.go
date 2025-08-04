// Package config provides configuration management for the mortgage calculator application.
package config

import (
	"fmt"
	"github.com/spf13/viper"
)

// Config represents the application configuration.
type Config struct {
	Server ServerConfig `mapstructure:"server"`
	Cache  CacheConfig  `mapstructure:"cache"`
}

// ServerConfig represents server configuration settings.
type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Host         string `mapstructure:"host"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
}

// CacheConfig represents cache configuration settings.
type CacheConfig struct {
	Type    string `mapstructure:"type"`
	TTL     int    `mapstructure:"ttl"`
	MaxSize int    `mapstructure:"max_size"`
}

// Load reads configuration from the specified file path.
func Load(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}

package config

import (
	"log"

	"github.com/nats-io/nats.go"
	"github.com/spf13/viper"
)

// Config holds all the application's configuration settings.
type Config struct {
	AppPort      string `mapstructure:"app_port"`
	DatabasePath string `mapstructure:"database_path"`
	NatsURL      string `mapstructure:"nats_url"`
}

// LoadConfig reads configuration from config.yaml
func LoadConfig() *Config {
	// Set the name and path of the config file (without extension)
	viper.SetConfigName("config")  // config.yaml
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")       // Look in current directory
	viper.AddConfigPath("./config") // Optional: look in ./config

	// Set default values (in case fields are missing in config.yaml)
	viper.SetDefault("app_port", "8000")
	viper.SetDefault("database_path", "test.db")
	viper.SetDefault("nats_url", nats.DefaultURL)

	// Read the config file
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("Failed to parse config into struct: %v", err)
	}

	return &cfg
}

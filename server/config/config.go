package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type AppConfig struct {
	Server  ServerConfig  `json:"server"`
	Storage StorageConfig `json:"storage"`
}

type ServerConfig struct {
	Addr      string `json:"addr"`
	Multicore bool   `json:"multicore"`
	Batch     uint32 `json:"batch"`
	QueueSize int    `json:"queueSize"`
}

type StorageConfig struct {
	MongoDB MongoDBConfig `json:"mongodb"`
}

type MongoDBConfig struct {
	URI                     string `json:"uri"`
	Database                string `json:"database"`
	AppName                 string `json:"appName"`
	MaxPoolSize             uint64 `json:"maxPoolSize"`
	ConnectTimeoutSeconds   int    `json:"connectTimeoutSeconds"`
	OperationTimeoutSeconds int    `json:"operationTimeoutSeconds"`
}

func LoadConfig(configPath string) (*AppConfig, error) {
	configBytes, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %q: %w", configPath, err)
	}

	cfg := new(AppConfig)
	if err := json.Unmarshal(configBytes, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file %q: %w", configPath, err)
	}

	applyConfigDefaults(cfg)
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func applyConfigDefaults(cfg *AppConfig) {
	if cfg.Server.Addr == "" {
		cfg.Server.Addr = "tcp://:2416"
	}
	if cfg.Server.Batch == 0 {
		cfg.Server.Batch = 10
	}
	if cfg.Server.QueueSize <= 0 {
		cfg.Server.QueueSize = 1000
	}
	if cfg.Storage.MongoDB.AppName == "" {
		cfg.Storage.MongoDB.AppName = "stackrythm-server"
	}
	if cfg.Storage.MongoDB.ConnectTimeoutSeconds <= 0 {
		cfg.Storage.MongoDB.ConnectTimeoutSeconds = 10
	}
	if cfg.Storage.MongoDB.OperationTimeoutSeconds <= 0 {
		cfg.Storage.MongoDB.OperationTimeoutSeconds = 5
	}
}

func validateConfig(cfg *AppConfig) error {
	mongoCfg := cfg.Storage.MongoDB
	if strings.TrimSpace(mongoCfg.URI) == "" {
		return fmt.Errorf("storage.mongodb.uri is required")
	}
	if strings.TrimSpace(mongoCfg.Database) == "" {
		return fmt.Errorf("storage.mongodb.database is required")
	}

	return nil
}

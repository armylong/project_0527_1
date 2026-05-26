package config

import (
	"pollution-api/src/internal/db"
)

type Config struct {
	Database db.DatabaseConfig `yaml:"database"`
	App      db.AppConfig      `yaml:"app"`
}

func LoadConfig(path string) (*Config, error) {
	cfg, err := db.LoadConfig(path)
	if err != nil {
		return nil, err
	}
	return &Config{
		Database: cfg.Database,
		App:      cfg.App,
	}, nil
}

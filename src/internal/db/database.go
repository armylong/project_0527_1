package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Database DatabaseConfig `yaml:"database"`
	App      AppConfig      `yaml:"app"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

type AppConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func Connect(cfg *DatabaseConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func InitSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS experiment_layers (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL UNIQUE,
		traffic_cap INTEGER NOT NULL DEFAULT 100,
		description TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS audience_rules (
		id SERIAL PRIMARY KEY,
		tag VARCHAR(100) NOT NULL,
		expression TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS experiments (
		id SERIAL PRIMARY KEY,
		name VARCHAR(200) NOT NULL,
		owner VARCHAR(100) NOT NULL,
		status VARCHAR(50) NOT NULL DEFAULT 'draft',
		layer_id INTEGER REFERENCES experiment_layers(id),
		audience_rule_id INTEGER REFERENCES audience_rules(id),
		description TEXT,
		start_date DATE,
		end_date DATE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS variant_groups (
		id SERIAL PRIMARY KEY,
		experiment_id INTEGER REFERENCES experiments(id) ON DELETE CASCADE,
		name VARCHAR(100) NOT NULL,
		ratio INTEGER NOT NULL DEFAULT 0,
		description TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS metric_definitions (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL UNIQUE,
		window INTEGER NOT NULL,
		description TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS exposure_logs (
		id SERIAL PRIMARY KEY,
		user_key VARCHAR(100) NOT NULL,
		experiment_id INTEGER REFERENCES experiments(id) ON DELETE CASCADE,
		variant_group_id INTEGER REFERENCES variant_groups(id),
		exposed_at TIMESTAMP NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS pollution_cases (
		id SERIAL PRIMARY KEY,
		experiment_id INTEGER REFERENCES experiments(id),
		related_experiment_id INTEGER REFERENCES experiments(id),
		severity VARCHAR(50) NOT NULL,
		reason TEXT NOT NULL,
		overlap_percentage FLOAT,
		affected_users_count INTEGER,
		detected_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		status VARCHAR(50) DEFAULT 'detected'
	);

	CREATE TABLE IF NOT EXISTS confidence_reports (
		id SERIAL PRIMARY KEY,
		experiment_id INTEGER REFERENCES experiments(id),
		score FLOAT NOT NULL,
		summary TEXT NOT NULL,
		metrics_evaluated TEXT,
		observation_days INTEGER,
		issues TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_exposure_logs_user_key ON exposure_logs(user_key);
	CREATE INDEX IF NOT EXISTS idx_exposure_logs_experiment_id ON exposure_logs(experiment_id);
	CREATE INDEX IF NOT EXISTS idx_exposure_logs_exposed_at ON exposure_logs(exposed_at);
	CREATE INDEX IF NOT EXISTS idx_experiments_layer_id ON experiments(layer_id);
	CREATE INDEX IF NOT EXISTS idx_experiments_status ON experiments(status);
	`

	_, err := db.Exec(schema)
	return err
}

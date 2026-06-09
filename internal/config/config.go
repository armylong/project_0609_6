package config

import "os"

type Config struct {
	Port       string `yaml:"port"`
	DBPath     string `yaml:"db_path"`
	Mode       string `yaml:"mode"`
	LogLevel   string `yaml:"log_level"`
	MaxWorkers int    `yaml:"max_workers"`
}

func Load() *Config {
	return &Config{
		Port:       getEnv("PORT", "8085"),
		DBPath:     getEnv("DB_PATH", "data/scheduler.db"),
		Mode:       getEnv("MODE", "release"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
		MaxWorkers: 10,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

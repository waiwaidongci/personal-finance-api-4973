package config

import "os"

type Config struct {
	Port           string
	DBPath         string
	MigrationsPath string
	GinMode        string
}

func Load() Config {
	return Config{
		Port:           getEnv("PORT", "18001"),
		DBPath:         getEnv("DB_PATH", "./data/personal_finance.db"),
		MigrationsPath: getEnv("MIGRATIONS_PATH", "./migrations"),
		GinMode:        getEnv("GIN_MODE", "release"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

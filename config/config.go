package config

import "os"

type Config struct {
	DBPath string
	Port   string
}

func Load() *Config {
	return &Config{
		//DBPath: getEnv("TODO_DBFILE", "../scheduler.db"),
		DBPath: getEnv("TODO_DBFILE", "scheduler.db"),
		Port:   getEnv("PORT", "7540"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

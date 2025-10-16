package config

import (
	"os"
	"strconv"
)

type Config struct {
	Server struct {
		Port string
	}
	Monitor struct {
		DefaultInterval int
		Timeout         int
		SlowThreshold   int
	}
}

func Load() *Config {
	config := &Config{}
	
	config.Server.Port = getEnv("SERVER_PORT", "8080")
	config.Monitor.DefaultInterval = getEnvInt("MONITOR_DEFAULT_INTERVAL", 60)
	config.Monitor.Timeout = getEnvInt("MONITOR_TIMEOUT", 10)
	config.Monitor.SlowThreshold = getEnvInt("MONITOR_SLOW_THRESHOLD", 1000)
	
	return config
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
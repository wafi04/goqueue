package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type RedisConfig struct {
	Addr     string `json:"addr"`
	DB       int    `json:"db"`
	Password string `json:"password"`
}

type EnvConfig struct {
	RedisConfig RedisConfig `json:"redis"`
}

func NewLoadConfig() (EnvConfig, error) {
	if err := godotenv.Load(".env"); err != nil {
		if err := godotenv.Load("../.env"); err != nil {
			if err := godotenv.Load("../../.env"); err != nil {
				println("Warning: .env file not found, using environment variables only")
			}
		}
	}

	config := EnvConfig{

		RedisConfig: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", ""),
			DB:       getIntEnv("REDIS_DB", 0),
			Password: getEnv("REDIS_PASSWORD", ""),
		},
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

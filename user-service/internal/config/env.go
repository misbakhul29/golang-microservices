package config

import (
	"os"
	"sync"

	"github.com/joho/godotenv"
)

var loadOnce sync.Once

func LoadEnv() {
	loadOnce.Do(func() {
		if err := godotenv.Load(".env"); err != nil {
			godotenv.Load("../../.env")
		}
	})
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

type Config struct {
	Port          string
	NodeEnv       string
	DatabaseURL   string
	RedisHost     string
	RedisPort     string
	RedisPassword string
}

var Cfg *Config

func init() {
	LoadEnv()
	Cfg = &Config{
		Port:          getEnv("PORT", "50051"),
		NodeEnv:       getEnv("NODE_ENV", "development"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://postgres:admin@localhost:5432/postgres?sslmode=disable"),
		RedisHost:     getEnv("REDIS_HOST", "localhost"),
		RedisPort:     getEnv("REDIS_PORT", "6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
	}
}

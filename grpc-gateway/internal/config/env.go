package config

import (
	"os"
	"sync"

	"github.com/joho/godotenv"
)

var loadOnce sync.Once

func LoadEnv() error {
	var err error
	loadOnce.Do(func() {
		err = godotenv.Load(".env")
		if err != nil {
			err = godotenv.Load("../../.env")
		}
	})
	if err != nil {
		return err
	}
	return nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

type Config struct {
	Port      string
	NodeEnv   string
	UserAddr  string
	AuthAddr  string
	BlastAddr string
}

var Cfg *Config

func init() {
	err := LoadEnv()
	if err != nil {
		panic("failed to load env file: " + err.Error())
	}
	Cfg = &Config{
		Port:      getEnv("PORT", "50000"),
		NodeEnv:   getEnv("NODE_ENV", "development"),
		UserAddr:  getEnv("USER_ADDRESS", "localhost:50052"),
		AuthAddr:  getEnv("AUTH_ADDRESS", "localhost:50051"),
		BlastAddr: getEnv("BLAST_ADDRESS", "localhost:50053"),
	}
}

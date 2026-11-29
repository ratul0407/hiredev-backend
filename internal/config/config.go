package config

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseUrl string
	Port        string
	FrontendUrl string
	GinMode     string
}

func LoadEnv() *Config {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	cfg := &Config{
		Port:        GetEnv("PORT"),
		DatabaseUrl: GetEnv("DATABASE_URL"),
		FrontendUrl: GetEnv("FRONTEND_URL"),
		GinMode:     GetEnv("GIN_MODE"),
	}

	if err := cfg.validate(); err != nil {
		log.Fatal(err)
	}
	return cfg
}

func (c *Config) validate() error {
	required := map[string]string{
		"DATABASE_URL": c.DatabaseUrl,
		"PORT":         c.Port,
		"Frontend_URL": c.FrontendUrl,
		"GIN_MODE":     c.GinMode,
	}
	for k, v := range required {
		if v == "" {
			return fmt.Errorf("missing required env var: %s", k)
		}
	}
	return nil
}

func GetEnv(key string) string {
	return os.Getenv(key)
}

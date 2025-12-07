package helpers

import (
	"errors"
	"fmt"
	"goApiBoilerplate/models"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnvConfig() (*models.EnvConfig, error) {
	err := godotenv.Load(".env")
	if err != nil {
		return nil, errors.New("error loading config")
	}
	cfg := models.EnvConfig{
		Env:      os.Getenv("APPENV"),
		HTTPPORT: os.Getenv("HTTPPORT"),
		DBPath:   os.Getenv("DB_PATH"),
	}

	if cfg.HTTPPORT == "" || cfg.DBPath == "" {
		return nil, fmt.Errorf("HTTP_ADDR is required")
	}

	return &cfg, nil
}

package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort         string
	DBDSN           string
	ContaboEndpoint string
	ContaboRegion   string
	ContaboBucket   string
	ContaboKey      string
	ContaboSecret   string
	ValidationAPI   string
	TransferAPI     string
}

func LoadConfig() *Config {
	_ = godotenv.Load() // ignore error, as it might not be present in prod

	cfg := &Config{
		AppPort:         getEnv("APP_PORT", "8080"),
		DBDSN:           getEnv("DB_DSN", "root:password@tcp(127.0.0.1:3306)/go_batch?charset=utf8mb4&parseTime=True&loc=Local"),
		ContaboEndpoint: getEnv("CONTABO_ENDPOINT", "https://eu2.contabostorage.com"),
		ContaboRegion:   getEnv("CONTABO_REGION", "eu2"),
		ContaboBucket:   getEnv("CONTABO_BUCKET", "my-bucket"),
		ContaboKey:      getEnv("CONTABO_ACCESS_KEY", ""),
		ContaboSecret:   getEnv("CONTABO_SECRET_KEY", ""),
		ValidationAPI:   getEnv("VALIDATION_API", "http://localhost:8080/mock/validate"),
		TransferAPI:     getEnv("TRANSFER_API", "http://localhost:8080/mock/transfer"),
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

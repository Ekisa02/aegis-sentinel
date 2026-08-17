package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName            string
	HTTPAddr           string
	APIKeys            []string
	DBDialect          string
	DBDSN              string
	CORSAllowedOrigins []string
	DetectorThreshold  float64
}

func Load() *Config {
	_ = godotenv.Load()
	cfg := &Config{
		AppName:   getEnv("APP_NAME", "aegis-sentinel"),
		HTTPAddr:  getEnv("HTTP_ADDR", ":8080"),
		DBDialect: getEnv("DB_DIALECT", "sqlite"),
		DBDSN:     getEnv("DB_DSN", "file:aegis.db?cache=shared&_fk=1"),
	}
	keys := strings.TrimSpace(getEnv("API_KEYS", "local-dev-key"))
	if keys != "" {
		cfg.APIKeys = splitAndTrim(keys)
	}
	cors := getEnv("CORS_ALLOWED_ORIGINS", "*")
	cfg.CORSAllowedOrigins = splitAndTrim(cors)
	cfg.DetectorThreshold = getEnvFloat("DETECTOR_THRESHOLD", 7.0)
	return cfg
}

func splitAndTrim(v string) []string {
	parts := strings.Split(v, ",")
	res := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			res = append(res, p)
		}
	}
	return res
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvFloat(key string, def float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

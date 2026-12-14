package config

import "os"

type Config struct {
	Port            string
	DatabaseURL     string
	NotificationURL string
	PostServiceURL  string
}

func Load() Config {
	return Config{
		Port:            getEnv("PORT", "8084"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/comment_db?sslmode=disable"),
		NotificationURL: getEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8086"),
		PostServiceURL:  getEnv("POST_SERVICE_URL", "http://localhost:8083"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

package config

import "os"

type Config struct {
	Port        string
	DatabaseURL string
	StoragePath string
	MaxUploadMB int64
}

func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8087"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/media_db?sslmode=disable"),
		StoragePath: getEnv("STORAGE_PATH", "./uploads"),
		MaxUploadMB: getEnvInt("MAX_UPLOAD_MB", 10),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	var n int64
	for _, c := range v {
		if c < '0' || c > '9' {
			return def
		}
		n = n*10 + int64(c-'0')
	}
	return n
}

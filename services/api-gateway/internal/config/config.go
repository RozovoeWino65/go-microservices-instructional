package config

import "os"

// Config holds the gateway runtime settings, including every upstream service URL.
type Config struct {
	Port                   string
	JWTSecret              string
	AuthServiceURL         string
	SubredditServiceURL    string
	PostServiceURL         string
	CommentServiceURL      string
	VoteServiceURL         string
	NotificationServiceURL string
	MediaServiceURL        string
}

// Load reads configuration from the environment with development defaults.
func Load() Config {
	return Config{
		Port:                   getEnv("PORT", "8080"),
		JWTSecret:              getEnv("JWT_SECRET", "dev-secret-change-me"),
		AuthServiceURL:         getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
		SubredditServiceURL:    getEnv("SUBREDDIT_SERVICE_URL", "http://localhost:8082"),
		PostServiceURL:         getEnv("POST_SERVICE_URL", "http://localhost:8083"),
		CommentServiceURL:      getEnv("COMMENT_SERVICE_URL", "http://localhost:8084"),
		VoteServiceURL:         getEnv("VOTE_SERVICE_URL", "http://localhost:8085"),
		NotificationServiceURL: getEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8086"),
		MediaServiceURL:        getEnv("MEDIA_SERVICE_URL", "http://localhost:8087"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

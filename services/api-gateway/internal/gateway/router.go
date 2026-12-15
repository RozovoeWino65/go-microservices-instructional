package gateway

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/reddit-clone/api-gateway/internal/config"
)

// NewRouter builds the full gateway routing table. Read endpoints are public;
// write endpoints and personalised reads are wrapped by the JWT middleware.
func NewRouter(cfg config.Config) (http.Handler, error) {
	auth, err := newServiceProxy(cfg.AuthServiceURL)
	if err != nil {
		return nil, err
	}
	subreddit, err := newServiceProxy(cfg.SubredditServiceURL)
	if err != nil {
		return nil, err
	}
	post, err := newServiceProxy(cfg.PostServiceURL)
	if err != nil {
		return nil, err
	}
	comment, err := newServiceProxy(cfg.CommentServiceURL)
	if err != nil {
		return nil, err
	}
	vote, err := newServiceProxy(cfg.VoteServiceURL)
	if err != nil {
		return nil, err
	}
	notification, err := newServiceProxy(cfg.NotificationServiceURL)
	if err != nil {
		return nil, err
	}
	media, err := newServiceProxy(cfg.MediaServiceURL)
	if err != nil {
		return nil, err
	}

	apiLogStore := NewAPILogStore()

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(APILogMiddleware(apiLogStore))
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// --- Development-only API log (metadata of proxied requests) ---
	// Local development aid: records live in memory and are wiped on restart.
	// GET returns the newest 250 entries, DELETE clears the buffer.
	r.Get("/dev/api-logs", HandleAPILogList(apiLogStore))
	r.Delete("/dev/api-logs", HandleAPILogClear(apiLogStore))

	// --- Public endpoints (no authentication) ---
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"api-gateway"}`))
	})
	r.Post("/register", auth.Public())
	r.Post("/login", auth.Public())
	r.Get("/subreddits", subreddit.Public())
	r.Get("/subreddits/{id}/posts", post.Public())
	r.Get("/posts/{id}", post.Public())
	r.Get("/posts/{id}/comments", comment.Public())
	r.Get("/votes/{target_type}/{target_id}", vote.Public())
	r.Get("/media/{filename}", media.Public())

	// --- Protected endpoints (JWT required) ---
	r.Group(func(pr chi.Router) {
		pr.Use(JWTMiddleware(cfg.JWTSecret))

		pr.Get("/me", auth.Protected())
		pr.Get("/notifications", notification.Protected())

		pr.Post("/subreddits", subreddit.Protected())
		pr.Post("/subreddits/{id}/join", subreddit.Protected())
		pr.Delete("/subreddits/{id}/join", subreddit.Protected())

		pr.Post("/posts", post.Protected())
		pr.Post("/posts/{id}/comments", comment.Protected())
		pr.Delete("/comments/{id}", comment.Protected())

		pr.Post("/votes", vote.Protected())
		pr.Post("/media/upload", media.Protected())
	})

	return r, nil
}

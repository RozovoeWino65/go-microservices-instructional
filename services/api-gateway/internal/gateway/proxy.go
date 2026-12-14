package gateway

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

// serviceProxy forwards requests to a single upstream microservice.
type serviceProxy struct {
	target *url.URL
	proxy  *httputil.ReverseProxy
}

func newServiceProxy(rawURL string) (*serviceProxy, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	return &serviceProxy{target: u, proxy: httputil.NewSingleHostReverseProxy(u)}, nil
}

// Public returns a handler that forwards without requiring authentication. Any
// client-supplied X-User-ID is stripped so it cannot be spoofed downstream.
func (s *serviceProxy) Public() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-User-ID")
		s.proxy.ServeHTTP(w, r)
	}
}

// Protected returns a handler that injects the authenticated user id (already
// verified by JWTMiddleware) as the X-User-ID header before forwarding.
func (s *serviceProxy) Protected() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-User-ID")
		if uid := UserIDFromContext(r.Context()); uid != "" {
			r.Header.Set("X-User-ID", uid)
		}
		s.proxy.ServeHTTP(w, r)
	}
}

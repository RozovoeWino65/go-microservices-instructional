package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/reddit-clone/comment-service/internal/domain"
)

// HTTPPostClient fetches post metadata from post-service over HTTP.
type HTTPPostClient struct {
	baseURL string
	http    *http.Client
}

func NewHTTPPostClient(baseURL string) *HTTPPostClient {
	return &HTTPPostClient{baseURL: baseURL, http: &http.Client{Timeout: 5 * time.Second}}
}

func (c *HTTPPostClient) GetPost(ctx context.Context, postID string) (*domain.PostInfo, error) {
	url := fmt.Sprintf("%s/posts/%s", c.baseURL, postID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("post-service returned status %d", resp.StatusCode)
	}
	var info domain.PostInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	return &info, nil
}

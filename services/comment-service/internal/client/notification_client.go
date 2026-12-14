package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/reddit-clone/comment-service/internal/domain"
)

// HTTPNotifier posts notification events to notification-service.
type HTTPNotifier struct {
	baseURL string
	http    *http.Client
}

func NewHTTPNotifier(baseURL string) *HTTPNotifier {
	return &HTTPNotifier{baseURL: baseURL, http: &http.Client{Timeout: 5 * time.Second}}
}

func (n *HTTPNotifier) Notify(ctx context.Context, payload domain.NotificationRequest) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	url := n.baseURL + "/internal/notifications"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := n.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("notification-service returned status %d", resp.StatusCode)
	}
	return nil
}

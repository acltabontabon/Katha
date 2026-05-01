package gitlab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client calls GitLab REST API v4 with PRIVATE-TOKEN auth.
type Client struct {
	HTTP *http.Client
}

func NewClient() *Client {
	return &Client{
		HTTP: &http.Client{Timeout: 25 * time.Second},
	}
}

func (c *Client) do(ctx context.Context, method, fullURL string, token string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("PRIVATE-TOKEN", strings.TrimSpace(token))
	req.Header.Set("User-Agent", "Katha")
	req.Header.Set("Accept", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) || errors.Is(err, context.DeadlineExceeded) {
			return nil, WrapUnreachable(err)
		}
		return nil, err
	}
	return res, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func readBody(res *http.Response, max int) ([]byte, error) {
	defer res.Body.Close()
	return io.ReadAll(io.LimitReader(res.Body, int64(max)))
}

// GetJSON GETs apiBase+path with query string.
func (c *Client) GetJSON(ctx context.Context, apiBase, path string, token string, q url.Values, out interface{}) (int, error) {
	u := strings.TrimRight(apiBase, "/") + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	res, err := c.do(ctx, http.MethodGet, u, token)
	if err != nil {
		return 0, err
	}
	body, err := readBody(res, 4<<20)
	if err != nil {
		return res.StatusCode, err
	}
	if res.StatusCode == http.StatusTooManyRequests {
		return res.StatusCode, errRateLimited
	}
	if res.StatusCode == http.StatusUnauthorized {
		return res.StatusCode, errAuth
	}
	if res.StatusCode == http.StatusForbidden && strings.Contains(strings.ToLower(string(body)), "invalid") {
		return res.StatusCode, errAuth
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return res.StatusCode, fmt.Errorf("gitlab http %d: %s", res.StatusCode, truncate(string(body), 512))
	}
	if out != nil && len(body) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			return res.StatusCode, err
		}
	}
	return res.StatusCode, nil
}

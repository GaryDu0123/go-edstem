// Package edstem provides a client for the regional Ed API.
package edstem

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultBaseURL = "https://us.edstem.org/api"

// Config customizes the regional API address and transport. Both fields are optional.
type Config struct {
	BaseURL    string
	HTTPClient *http.Client
}

// Client may be shared among goroutines.
type Client struct {
	token, base string
	http        *http.Client
}

// NewClient creates a client without making a network request. A nil config uses US defaults.
func NewClient(token string, config *Config) (*Client, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, fmt.Errorf("edstem: empty API token")
	}
	base := DefaultBaseURL
	h := &http.Client{Timeout: 30 * time.Second}
	if config != nil {
		if config.BaseURL != "" {
			base = strings.TrimRight(config.BaseURL, "/")
		}
		if config.HTTPClient != nil {
			h = config.HTTPClient
		}
	}
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("edstem: invalid API base URL")
	}
	return &Client{token, base, h}, nil
}

// APIError reports an unsuccessful HTTP response. Body holds up to 4 KiB of server detail.
type APIError struct {
	Method, Path     string
	StatusCode       int
	Body, RetryAfter string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("edstem: %s %s: HTTP %d", e.Method, e.Path, e.StatusCode)
}

func (c *Client) request(ctx context.Context, method, path, contentType string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return &APIError{Method: method, Path: req.URL.Path, StatusCode: resp.StatusCode, Body: string(detail), RetryAfter: resp.Header.Get("Retry-After")}
	}
	if out == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		return err
	}
	if err = json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("edstem: decoding %s %s: %w", method, req.URL.Path, err)
	}
	return nil
}

// resource extracts the named payload. A missing key indicates an incompatible response.
func resource[T any](c *Client, ctx context.Context, method, path, key string, input any) (T, error) {
	var zero T
	var body io.Reader
	var contentType string
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return zero, err
		}
		body = bytes.NewReader(data)
		contentType = "application/json"
	}
	var envelope map[string]json.RawMessage
	if err := c.request(ctx, method, path, contentType, body, &envelope); err != nil {
		return zero, err
	}
	return unpack[T](envelope, key)
}

func unpack[T any](envelope map[string]json.RawMessage, key string) (T, error) {
	var value T
	data := envelope[key]
	if len(data) == 0 || string(data) == "null" {
		return value, fmt.Errorf("edstem: response missing %q", key)
	}
	err := json.Unmarshal(data, &value)
	return value, err
}

package linode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.linode.com/v4"
	defaultAgent   = "linode-inventory-sdk/0.1.0"
	maxBodySize    = 10 << 20
	maxRetryWait   = 30 * time.Second
)

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
	userAgent  string
	maxRetries int
}

var (
	ErrUnauthorized     = errors.New("linode: unauthorized")
	ErrPermissionDenied = errors.New("linode: permission denied")
	ErrNotFound         = errors.New("linode: resource not found")
	ErrValidation       = errors.New("linode: validation failed")
	ErrRateLimited      = errors.New("linode: rate limited")
	ErrServer           = errors.New("linode: server error")
)

func NewClient(token string, opts ...Option) (*Client, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("API token is required")
	}

	client := &Client{
		baseURL:    defaultBaseURL,
		token:      token,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		userAgent:  defaultAgent,
		maxRetries: 2,
	}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("client option cannot be nil")
		}
		if err := opt(client); err != nil {
			return nil, err
		}
	}

	return client, nil
}

func (c *Client) get(ctx context.Context, path string, query url.Values, filter map[string]any, result any) error {
	if ctx == nil {
		return errors.New("context is required")
	}

	endpoint, err := url.Parse(strings.TrimRight(c.baseURL, "/") + path)
	if err != nil {
		return fmt.Errorf("build API URL: %w", err)
	}
	endpoint.RawQuery = query.Encode()

	var filterJSON string
	if filter != nil {
		data, err := json.Marshal(filter)
		if err != nil {
			return fmt.Errorf("encode filter: %w", err)
		}
		filterJSON = string(data)
	}

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
		if err != nil {
			return fmt.Errorf("create API request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.userAgent)
		if filterJSON != "" {
			req.Header.Set("X-Filter", filterJSON)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("send API request: %w", err)
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBodySize+1))
		closeErr := resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read API response: %w", readErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close API response: %w", closeErr)
		}
		if len(body) > maxBodySize {
			return errors.New("API response is too large")
		}

		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			apiErr := newAPIError(resp.StatusCode, body)
			if attempt < c.maxRetries && shouldRetry(resp.StatusCode) {
				delay := retryDelay(resp.Header, attempt)
				if delay > maxRetryWait {
					return apiErr
				}
				if err := wait(ctx, delay); err != nil {
					return fmt.Errorf("wait to retry API request: %w", err)
				}
				continue
			}
			return apiErr
		}

		if result == nil || len(body) == 0 {
			return nil
		}
		if err := json.Unmarshal(body, result); err != nil {
			return fmt.Errorf("decode API response: %w", err)
		}
		return nil
	}

	return errors.New("API request could not be completed")
}

func shouldRetry(status int) bool {
	return status == http.StatusTooManyRequests ||
		status == http.StatusBadGateway ||
		status == http.StatusServiceUnavailable ||
		status == http.StatusGatewayTimeout
}

func retryDelay(header http.Header, attempt int) time.Duration {
	if value := header.Get("Retry-After"); value != "" {
		if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
			return time.Duration(seconds) * time.Second
		}
		if retryAt, err := http.ParseTime(value); err == nil {
			if delay := time.Until(retryAt); delay > 0 {
				return delay
			}
			return 0
		}
	}

	if value := header.Get("X-RateLimit-Reset"); value != "" {
		if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
			if delay := time.Until(time.Unix(seconds, 0)); delay > 0 {
				return delay
			}
			return 0
		}
	}

	delay := time.Second << attempt
	if delay > maxRetryWait {
		return maxRetryWait
	}
	return delay
}

func wait(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

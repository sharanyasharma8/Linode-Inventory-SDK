package linode

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type Option func(*Client) error

func WithBaseURL(value string) Option {
	return func(c *Client) error {
		parsed, err := url.Parse(strings.TrimSpace(value))
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return errors.New("base URL must be a valid HTTP or HTTPS URL")
		}
		if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			return errors.New("base URL cannot contain credentials, query, or fragment")
		}
		c.baseURL = strings.TrimRight(parsed.String(), "/")
		return nil
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) error {
		if client == nil {
			return errors.New("HTTP client cannot be nil")
		}
		c.httpClient = client
		return nil
	}
}

func WithUserAgent(value string) Option {
	return func(c *Client) error {
		value = strings.TrimSpace(value)
		if value == "" {
			return errors.New("user agent cannot be empty")
		}
		c.userAgent = value
		return nil
	}
}

func WithMaxRetries(value int) Option {
	return func(c *Client) error {
		if value < 0 || value > 5 {
			return fmt.Errorf("max retries must be between 0 and 5")
		}
		c.maxRetries = value
		return nil
	}
}

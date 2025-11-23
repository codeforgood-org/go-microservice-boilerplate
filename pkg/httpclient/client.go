package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/codeforgood-org/go-microservice-boilerplate/pkg/circuitbreaker"
	"github.com/codeforgood-org/go-microservice-boilerplate/pkg/retry"
)

// Client is an HTTP client with retry and circuit breaker
type Client struct {
	httpClient     *http.Client
	retryConfig    *retry.Config
	circuitBreaker *circuitbreaker.CircuitBreaker
	baseURL        string
	defaultHeaders map[string]string
}

// Config holds HTTP client configuration
type Config struct {
	Timeout               time.Duration
	MaxRetries            int
	RetryDelay            time.Duration
	CircuitBreakerEnabled bool
	BaseURL               string
	DefaultHeaders        map[string]string
}

// DefaultConfig returns default HTTP client configuration
func DefaultConfig() *Config {
	return &Config{
		Timeout:               30 * time.Second,
		MaxRetries:            3,
		RetryDelay:            100 * time.Millisecond,
		CircuitBreakerEnabled: true,
		DefaultHeaders:        make(map[string]string),
	}
}

// NewClient creates a new HTTP client
func NewClient(config *Config) *Client {
	if config == nil {
		config = DefaultConfig()
	}

	client := &Client{
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		retryConfig: &retry.Config{
			MaxAttempts:  config.MaxRetries,
			InitialDelay: config.RetryDelay,
			MaxDelay:     5 * time.Second,
			Multiplier:   2.0,
		},
		baseURL:        config.BaseURL,
		defaultHeaders: config.DefaultHeaders,
	}

	if config.CircuitBreakerEnabled {
		client.circuitBreaker = circuitbreaker.New(&circuitbreaker.Config{
			MaxFailures:  5,
			Timeout:      10 * time.Second,
			ResetTimeout: 30 * time.Second,
		})
	}

	return client
}

// Get performs a GET request
func (c *Client) Get(ctx context.Context, path string, headers map[string]string) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodGet, path, nil, headers)
}

// Post performs a POST request
func (c *Client) Post(ctx context.Context, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodPost, path, body, headers)
}

// Put performs a PUT request
func (c *Client) Put(ctx context.Context, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodPut, path, body, headers)
}

// Delete performs a DELETE request
func (c *Client) Delete(ctx context.Context, path string, headers map[string]string) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodDelete, path, nil, headers)
}

// Patch performs a PATCH request
func (c *Client) Patch(ctx context.Context, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodPatch, path, body, headers)
}

// doRequest performs an HTTP request with retry and circuit breaker
func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	url := c.baseURL + path

	var resp *http.Response
	var err error

	// Create request function
	requestFunc := func() error {
		req, err := c.createRequest(ctx, method, url, body)
		if err != nil {
			return err
		}

		// Add headers
		c.addHeaders(req, headers)

		resp, err = c.httpClient.Do(req)
		if err != nil {
			return err
		}

		// Check if response is an error
		if resp.StatusCode >= 500 {
			return fmt.Errorf("server error: %d", resp.StatusCode)
		}

		return nil
	}

	// Execute with retry
	executeFunc := func() error {
		if c.circuitBreaker != nil {
			return c.circuitBreaker.Execute(requestFunc)
		}
		return requestFunc()
	}

	err = retry.Do(ctx, c.retryConfig, executeFunc)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// createRequest creates an HTTP request
func (c *Client) createRequest(ctx context.Context, method, url string, body interface{}) (*http.Request, error) {
	var bodyReader io.Reader

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	return req, nil
}

// addHeaders adds headers to the request
func (c *Client) addHeaders(req *http.Request, headers map[string]string) {
	// Add default headers
	for key, value := range c.defaultHeaders {
		req.Header.Set(key, value)
	}

	// Add request-specific headers
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// Set Content-Type if not set
	if req.Header.Get("Content-Type") == "" && req.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
}

// DecodeJSON decodes JSON response
func DecodeJSON(resp *http.Response, v interface{}) error {
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP error %d: %s", resp.StatusCode, string(body))
	}

	return json.NewDecoder(resp.Body).Decode(v)
}

package dian

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// Default configuration values.
const (
	DefaultTimeout           = 30 * time.Second
	DefaultConnectTimeout    = 10 * time.Second
	DefaultIdleTimeout       = 90 * time.Second
	DefaultMaxIdleConns      = 100
	DefaultMaxIdleConnsHost  = 10
	DefaultMaxRetries        = 0
	DefaultRetryDelay        = time.Second
)

// Client is an HTTP client for DIAN web services.
type Client struct {
	httpClient  *http.Client
	timeout     time.Duration
	maxRetries  int
	retryDelay  time.Duration
}

// Option configures the Client.
type Option func(*Client)

// WithTimeout sets the request timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		c.timeout = d
	}
}

// WithRetry configures retry behavior.
func WithRetry(maxRetries int, delay time.Duration) Option {
	return func(c *Client) {
		c.maxRetries = maxRetries
		c.retryDelay = delay
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// NewClient creates a new DIAN HTTP client.
func NewClient(opts ...Option) *Client {
	c := &Client{
		timeout:    DefaultTimeout,
		maxRetries: DefaultMaxRetries,
		retryDelay: DefaultRetryDelay,
	}

	for _, opt := range opts {
		opt(c)
	}

	if c.httpClient == nil {
		c.httpClient = &http.Client{
			Timeout: c.timeout,
			Transport: &http.Transport{
				DialContext: (&net.Dialer{
					Timeout:   DefaultConnectTimeout,
					KeepAlive: 30 * time.Second,
				}).DialContext,
				MaxIdleConns:        DefaultMaxIdleConns,
				MaxIdleConnsPerHost: DefaultMaxIdleConnsHost,
				IdleConnTimeout:     DefaultIdleTimeout,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		}
	}

	return c
}

// Send sends a signed SOAP envelope to the DIAN endpoint.
func (c *Client) Send(envelope []byte, endpoint, soapAction string) (*Response, error) {
	return c.SendContext(context.Background(), envelope, endpoint, soapAction)
}

// SendContext sends a signed SOAP envelope with context support.
func (c *Client) SendContext(ctx context.Context, envelope []byte, endpoint, soapAction string) (*Response, error) {
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			delay := c.retryDelay * time.Duration(1<<(attempt-1))
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		resp, err := c.doRequest(ctx, envelope, endpoint, soapAction)
		if err == nil {
			return resp, nil
		}

		lastErr = err

		// Don't retry on SOAP faults or context cancellation
		if _, ok := err.(*SOAPFault); ok {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}

	return nil, lastErr
}

// doRequest performs the actual HTTP request.
func (c *Client) doRequest(ctx context.Context, envelope []byte, endpoint, soapAction string) (*Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(envelope))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrConnection, err)
	}

	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", soapAction)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			return nil, ErrTimeout
		}
		return nil, fmt.Errorf("%w: %v", ErrConnection, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to read response: %v", ErrInvalidResponse, err)
	}

	if resp.StatusCode != http.StatusOK {
		// Try to parse as SOAP fault
		if parsed, parseErr := ParseResponse(body); parseErr != nil {
			if soapFault, ok := parseErr.(*SOAPFault); ok {
				return nil, soapFault
			}
		} else {
			return parsed, nil
		}
		return nil, fmt.Errorf("%w: HTTP %d", ErrConnection, resp.StatusCode)
	}

	return ParseResponse(body)
}

// Close closes idle connections.
func (c *Client) Close() {
	if t, ok := c.httpClient.Transport.(*http.Transport); ok {
		t.CloseIdleConnections()
	}
}

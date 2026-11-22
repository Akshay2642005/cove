package webhook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"syscall"
	"time"

	"backend/internal/config"
	"backend/internal/lib/security"
)

// ErrDestinationRejected marks a destination that failed SSRF validation. The
// caller treats it as a permanent failure.
var ErrDestinationRejected = errors.New("destination rejected")

// URLValidator validates a destination URL. security.ValidateDestinationURL is
// the production implementation; tests can inject a permissive validator.
type URLValidator func(ctx context.Context, raw string) error

// Request describes one webhook attempt.
type Request struct {
	URL     string
	Headers http.Header
	Body    []byte
}

// Response captures the outbound HTTP result.
type Response struct {
	StatusCode int
	Body       []byte
	Duration   time.Duration
}

// Client sends webhook requests with SSRF protections.
type Client struct {
	cfg      config.DeliveryConfig
	validate URLValidator
	http     *http.Client
}

// NewClient builds a production client. Redirects are never followed and
// destinations are validated before every attempt and again at connection time.
func NewClient(cfg config.DeliveryConfig, validator URLValidator) *Client {
	if validator == nil {
		validator = security.ValidateDestinationURL
	}
	return newClient(cfg, validator, secureControl)
}

// NewClientWithControl builds a client with an injectable URL validator and
// dialer control. Tests use it to reach httptest servers while production uses
// NewClient.
func NewClientWithControl(cfg config.DeliveryConfig, validator URLValidator, control func(network, address string, c syscall.RawConn) error) *Client {
	if validator == nil {
		validator = security.ValidateDestinationURL
	}
	if control == nil {
		control = func(network, address string, c syscall.RawConn) error { return nil }
	}
	return newClient(cfg, validator, control)
}

func newClient(cfg config.DeliveryConfig, validator URLValidator, control func(network, address string, c syscall.RawConn) error) *Client {
	cfg = config.NormalizeDeliveryConfig(cfg)
	dialer := &net.Dialer{
		Timeout:   cfg.ConnectTimeout,
		KeepAlive: 30 * time.Second,
		Control:   control,
	}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   cfg.ConnectTimeout,
		ExpectContinueTimeout: time.Second,
	}
	return &Client{
		cfg:      cfg,
		validate: validator,
		http: &http.Client{
			Transport: transport,
			Timeout:   cfg.Timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func secureControl(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("invalid destination address: %w", err)
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("invalid destination address: %s", host)
	}
	if security.IsProhibitedIP(ip) {
		return fmt.Errorf("destination address is prohibited: %s", host)
	}
	return nil
}

// Deliver sends one webhook request and returns the response metadata. A
// non-nil error means no usable HTTP response was received.
func (c *Client) Deliver(ctx context.Context, req Request) (Response, error) {
	started := time.Now()

	if err := c.validate(ctx, req.URL); err != nil {
		return Response{Duration: time.Since(started)}, fmt.Errorf("%w: %v", ErrDestinationRejected, err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, req.URL, nil)
	if err != nil {
		return Response{Duration: time.Since(started)}, fmt.Errorf("%w: %v", ErrDestinationRejected, err)
	}
	for key, values := range req.Headers {
		for _, value := range values {
			httpReq.Header.Add(key, value)
		}
	}
	httpReq.Body = io.NopCloser(bytes.NewReader(req.Body))
	httpReq.ContentLength = int64(len(req.Body))
	if httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return Response{Duration: time.Since(started)}, fmt.Errorf("deliver webhook: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes))
	if readErr != nil {
		return Response{StatusCode: resp.StatusCode, Duration: time.Since(started)}, fmt.Errorf("read webhook response: %w", readErr)
	}

	return Response{
		StatusCode: resp.StatusCode,
		Body:       body,
		Duration:   time.Since(started),
	}, nil
}

package webhook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"syscall"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"backend/internal/config"
	"backend/internal/lib/security"
	coveotel "backend/internal/otel"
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
	policy   *security.DestinationPolicy
	http     *http.Client
}

// NewClient builds a production client. Redirects are never followed and
// destinations are validated before every attempt and again at connection time.
func NewClient(cfg config.DeliveryConfig, validator URLValidator) *Client {
	if validator == nil {
		validator = security.ValidateDestinationURL
	}
	return newClient(cfg, validator, secureControl, nil)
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
	return newClient(cfg, validator, control, nil)
}

// NewClientWithPolicy builds a client that applies the supplied SSRF policy at
// validation and connection time. A nil policy keeps the default strict
// behaviour.
func NewClientWithPolicy(cfg config.DeliveryConfig, validator URLValidator, policy *security.DestinationPolicy) *Client {
	if validator == nil {
		p := policy
		validator = func(ctx context.Context, raw string) error {
			return security.ValidateDestinationURLWithPolicy(ctx, raw, p)
		}
	}
	control := func(network, address string, c syscall.RawConn) error {
		err := security.NewConnectionControl(policy)(network, address, c)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrDestinationRejected, err)
		}
		return nil
	}
	return newClient(cfg, validator, control, policy)
}

// NewClientWithControlAndPolicy builds a client with an injectable validator and
// control plus a destination policy. Tests use it to simulate rebinding and
// allowlisted destinations.
func NewClientWithControlAndPolicy(cfg config.DeliveryConfig, validator URLValidator, control func(network, address string, c syscall.RawConn) error, policy *security.DestinationPolicy) *Client {
	if validator == nil {
		p := policy
		validator = func(ctx context.Context, raw string) error {
			return security.ValidateDestinationURLWithPolicy(ctx, raw, p)
		}
	}
	if control == nil {
		control = func(network, address string, c syscall.RawConn) error {
			err := security.NewConnectionControl(policy)(network, address, c)
			if err != nil {
				return fmt.Errorf("%w: %w", ErrDestinationRejected, err)
			}
			return nil
		}
	}
	return newClient(cfg, validator, control, policy)
}

func newClient(cfg config.DeliveryConfig, validator URLValidator, control func(network, address string, c syscall.RawConn) error, policy *security.DestinationPolicy) *Client {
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
		policy:   policy,
		http: &http.Client{
			Transport: transport,
			Timeout:   cfg.Timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func secureControl(network, address string, _ syscall.RawConn) error {
	err := security.NewConnectionControl(nil)(network, address, nil)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrDestinationRejected, err)
	}
	return nil
}

// Deliver sends one webhook request and returns the response metadata. A
// non-nil error means no usable HTTP response was received.
func (c *Client) Deliver(ctx context.Context, req Request) (resp Response, err error) {
	started := time.Now()

	ctx, span := otel.Tracer(coveotel.TracerName).Start(ctx, "webhook.deliver")
	defer func() {
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		span.End()
	}()

	span.SetAttributes(attribute.String("http.method", http.MethodPost))
	if u, parseErr := url.Parse(req.URL); parseErr == nil {
		span.SetAttributes(attribute.String("http.url", u.Host+u.EscapedPath()))
	}

	if vErr := c.validate(ctx, req.URL); vErr != nil {
		err = fmt.Errorf("%w: %w", ErrDestinationRejected, vErr)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return Response{Duration: time.Since(started)}, err
	}

	httpReq, rErr := http.NewRequestWithContext(ctx, http.MethodPost, req.URL, nil)
	if rErr != nil {
		err = fmt.Errorf("%w: %w", ErrDestinationRejected, rErr)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return Response{Duration: time.Since(started)}, err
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

	httpResp, err := c.http.Do(httpReq)
	if err != nil {
		if errors.Is(err, ErrDestinationRejected) {
			err = fmt.Errorf("%w: %w", ErrDestinationRejected, err)
		} else {
			err = fmt.Errorf("deliver webhook: %w", err)
		}
		return Response{Duration: time.Since(started)}, err
	}
	defer func() {
		_ = httpResp.Body.Close()
	}()

	body, readErr := io.ReadAll(io.LimitReader(httpResp.Body, c.cfg.MaxResponseBytes))
	if readErr != nil {
		err = fmt.Errorf("read webhook response: %w", readErr)
		return Response{StatusCode: httpResp.StatusCode, Duration: time.Since(started)}, err
	}

	resp = Response{
		StatusCode: httpResp.StatusCode,
		Body:       body,
		Duration:   time.Since(started),
	}
	span.SetAttributes(attribute.Int("http.response.status_code", resp.StatusCode))
	return resp, nil
}

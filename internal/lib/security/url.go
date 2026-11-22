package security

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"
)

// ValidateDestinationURL validates an untrusted destination URL for use as a
// webhook endpoint. It enforces scheme, hostname and DNS resolution rules to
// mitigate SSRF. DNS is resolved here; delivery code must re-validate at
// connection time to prevent DNS rebinding.
func ValidateDestinationURL(ctx context.Context, raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return errors.New("url is required")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("invalid url")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("url scheme must be http or https")
	}
	if u.Host == "" {
		return errors.New("url host is required")
	}
	if u.User != nil {
		return errors.New("url must not contain credentials")
	}

	host := u.Hostname()
	if host == "" {
		return errors.New("url host is required")
	}

	lower := strings.ToLower(host)
	if lower == "localhost" || strings.HasSuffix(lower, ".localhost") {
		return errors.New("localhost destinations are not allowed")
	}

	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return errors.New("unable to resolve url host")
	}
	if len(ips) == 0 {
		return errors.New("url host did not resolve")
	}
	for _, ipa := range ips {
		if IsProhibitedIP(ipa.IP) {
			return errors.New("destination resolves to a prohibited address")
		}
	}

	return nil
}

// IsProhibitedIP reports whether an IP address must not be used as a webhook
// destination. Delivery code calls it again at connection time.
func IsProhibitedIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	return false
}

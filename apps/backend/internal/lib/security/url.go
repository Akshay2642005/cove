package security

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"syscall"
)

// ValidateDestinationURL validates an untrusted destination URL for use as a
// webhook endpoint. It enforces scheme, hostname and DNS resolution rules to
// mitigate SSRF. DNS is resolved here; delivery code must re-validate at
// connection time to prevent DNS rebinding.
func ValidateDestinationURL(ctx context.Context, raw string) error {
	return ValidateDestinationURLWithPolicy(ctx, raw, nil)
}

// DestinationPolicy carries the development only CIDR exception for SSRF
// validation. A nil policy means the default strict behaviour.
type DestinationPolicy struct {
	AllowedCIDRs []net.IPNet
}

// NewDestinationPolicy parses a list of CIDR strings into a policy. An invalid
// entry is an error.
func NewDestinationPolicy(cidrs []string) (*DestinationPolicy, error) {
	policy := &DestinationPolicy{}
	for _, cidr := range cidrs {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			return nil, err
		}
		policy.AllowedCIDRs = append(policy.AllowedCIDRs, *network)
	}
	return policy, nil
}

// ValidateDestinationURLWithPolicy is the policy aware version of
// ValidateDestinationURL. A nil policy keeps the default strict behaviour.
func ValidateDestinationURLWithPolicy(ctx context.Context, raw string, policy *DestinationPolicy) error {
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
		if IsProhibitedIPWithPolicy(ipa.IP, policy) {
			return errors.New("destination resolves to a prohibited address")
		}
	}

	return nil
}

// IsProhibitedIP reports whether an IP address must not be used as a webhook
// destination. Delivery code calls it again at connection time.
func IsProhibitedIP(ip net.IP) bool {
	return IsProhibitedIPWithPolicy(ip, nil)
}

// IsProhibitedIPWithPolicy applies the destination policy. A nil policy keeps
// the default strict behaviour.
func IsProhibitedIPWithPolicy(ip net.IP, policy *DestinationPolicy) bool {
	if ip == nil {
		return true
	}

	unwrapped := ip
	if v4 := ip.To4(); v4 != nil && len(ip) == net.IPv6len && ip[10] == 0xff && ip[11] == 0xff {
		unwrapped = v4
	}

	if unwrapped.IsMulticast() || unwrapped.IsUnspecified() ||
		unwrapped.IsLinkLocalUnicast() || unwrapped.IsLinkLocalMulticast() {
		return true
	}

	for _, blocked := range metadataAddresses() {
		if unwrapped.Equal(blocked) {
			return true
		}
	}

	if policy != nil {
		for _, network := range policy.AllowedCIDRs {
			if network.Contains(unwrapped) {
				return false
			}
		}
	}

	if unwrapped.IsLoopback() || unwrapped.IsPrivate() {
		return true
	}
	return false
}

func metadataAddresses() []net.IP {
	return []net.IP{
		net.ParseIP("169.254.169.254"),
		net.ParseIP("169.254.170.2"),
		net.ParseIP("100.100.100.200"),
		net.ParseIP("fd00:ec2::254"),
	}
}

// NewConnectionControl returns a dialer control that applies the policy at
// connection time.
func NewConnectionControl(policy *DestinationPolicy) func(network, address string, c syscall.RawConn) error {
	return func(_, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return fmt.Errorf("invalid destination address: %w", err)
		}
		ip := net.ParseIP(host)
		if ip == nil {
			return fmt.Errorf("invalid destination address: %s", host)
		}
		if IsProhibitedIPWithPolicy(ip, policy) {
			return fmt.Errorf("destination address is prohibited: %s", host)
		}
		return nil
	}
}

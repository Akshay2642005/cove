package security

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateDestinationURLAcceptsPublicLiteral(t *testing.T) {
	err := ValidateDestinationURL(context.Background(), "http://93.184.216.34/webhook")
	assert.NoError(t, err)
}

func TestValidateDestinationURLRejectsNonHTTPSchemes(t *testing.T) {
	err := ValidateDestinationURL(context.Background(), "ftp://93.184.216.34/webhook")
	require.Error(t, err)
}

func TestValidateDestinationURLRejectsLocalhost(t *testing.T) {
	err := ValidateDestinationURL(context.Background(), "http://localhost/webhook")
	require.Error(t, err)
}

func TestValidateDestinationURLRejectsLoopbackAndPrivate(t *testing.T) {
	err := ValidateDestinationURL(context.Background(), "http://127.0.0.1/webhook")
	require.Error(t, err)
	err = ValidateDestinationURL(context.Background(), "http://10.0.0.1/webhook")
	require.Error(t, err)
}

func TestValidateDestinationURLRejectsLinkLocalAndMetadata(t *testing.T) {
	err := ValidateDestinationURL(context.Background(), "http://169.254.169.254/latest/meta-data")
	require.Error(t, err)
}

func TestValidateDestinationURLRejectsUserInfo(t *testing.T) {
	err := ValidateDestinationURL(context.Background(), "http://user:pass@93.184.216.34/webhook")
	require.Error(t, err)
}

func TestValidateDestinationURLRejectsUnresolvableHost(t *testing.T) {
	err := ValidateDestinationURL(context.Background(), "http://this-host-does-not-exist.invalid/webhook")
	require.Error(t, err)
}

func TestValidateDestinationURLRequiresHost(t *testing.T) {
	err := ValidateDestinationURL(context.Background(), "http:///webhook")
	require.Error(t, err)
}

func TestIsProhibitedIPCategories(t *testing.T) {
	cases := []struct {
		ip   string
		want bool
	}{
		// allowed public addresses
		{"93.184.216.34", false},
		{"8.8.8.8", false},
		{"2001:4860:4860::8888", false},
		// loopback
		{"127.0.0.1", true},
		{"127.0.0.53", true},
		{"::1", true},
		{"::ffff:127.0.0.1", true},
		// private ranges
		{"10.0.0.1", true},
		{"172.16.0.1", true},
		{"192.168.1.1", true},
		{"fc00::1", true},
		{"fd00:ec2::254", true},
		// link-local + cloud metadata
		{"169.254.169.254", true},
		{"169.254.0.1", true},
		{"fe80::1", true},
		// multicast / unspecified
		{"224.0.0.1", true},
		{"ff02::1", true},
		{"0.0.0.0", true},
		{"::", true},
	}
	for _, tc := range cases {
		t.Run(tc.ip, func(t *testing.T) {
			ip := net.ParseIP(tc.ip)
			require.NotNil(t, ip)
			assert.Equal(t, tc.want, IsProhibitedIP(ip))
		})
	}
}

func TestValidateDestinationURLRejectsProhibitedLiteralIPs(t *testing.T) {
	cases := []string{
		"http://127.0.0.1/webhook",
		"http://10.0.0.1/webhook",
		"http://169.254.169.254/latest/meta-data",
		"http://[::1]/webhook",
		"http://[::ffff:127.0.0.1]/webhook",
		"http://[fd00:ec2::254]/webhook",
	}
	for _, raw := range cases {
		t.Run(raw, func(t *testing.T) {
			err := ValidateDestinationURL(context.Background(), raw)
			require.Error(t, err)
		})
	}
}

func TestDestinationPolicyAllowsLoopback(t *testing.T) {
	policy, err := NewDestinationPolicy([]string{"127.0.0.1/32"})
	require.NoError(t, err)
	err = ValidateDestinationURLWithPolicy(context.Background(), "http://127.0.0.1/webhook", policy)
	require.NoError(t, err)
	assert.False(t, IsProhibitedIPWithPolicy(net.ParseIP("127.0.0.1"), policy))
}

func TestDestinationPolicyBlocksMetadataEvenWhenAllowlisted(t *testing.T) {
	policy, err := NewDestinationPolicy([]string{"169.254.0.0/16"})
	require.NoError(t, err)
	err = ValidateDestinationURLWithPolicy(context.Background(), "http://169.254.169.254/latest/meta-data", policy)
	require.Error(t, err)
	assert.True(t, IsProhibitedIPWithPolicy(net.ParseIP("169.254.169.254"), policy))
	assert.True(t, IsProhibitedIPWithPolicy(net.ParseIP("fd00:ec2::254"), policy))
}

func TestDestinationPolicyNilKeepsStrictBehaviour(t *testing.T) {
	err := ValidateDestinationURLWithPolicy(context.Background(), "http://127.0.0.1/webhook", nil)
	require.Error(t, err)
}

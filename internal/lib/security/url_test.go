package security

import (
	"context"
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

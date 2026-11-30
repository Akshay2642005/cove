package service_test

import (
	"testing"

	"backend/internal/repository"
	"backend/internal/service"
	testutils "backend/internal/testing"

	"github.com/stretchr/testify/require"
)

func TestNewServicesWiresEveryService(t *testing.T) {
	_, srv, cleanup := testutils.SetupTest(t)
	t.Cleanup(cleanup)

	repos := repository.NewRepositories(srv)
	services, err := service.NewServices(srv, repos)
	require.NoError(t, err)
	require.NotNil(t, services)
	require.NotNil(t, services.Auth)
	require.NotNil(t, services.Endpoint)
	require.NotNil(t, services.Event)
	require.NotNil(t, services.Subscription)
}

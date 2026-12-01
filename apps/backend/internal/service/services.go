package service

import (
	"backend/internal/config"
	"backend/internal/lib/job"
	"backend/internal/lib/security"
	"backend/internal/lib/webhook"
	"backend/internal/repository"
	"backend/internal/server"
)

type Services struct {
	Auth         *AuthService
	User         *UserService
	Project      *ProjectService
	APIKey       *APIKeyService
	Job          *job.JobService
	Endpoint     *EndpointService
	Event        *EventService
	Subscription *SubscriptionService
	Delivery     *DeliveryService
	Outbox       *OutboxDispatcher
	Overview     *OverviewService
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	policy, err := security.NewDestinationPolicy(s.Config.Delivery.AllowedPrivateCIDRs)
	if err != nil {
		return nil, err
	}

	endpointService := NewEndpointServiceWithPolicy(repos.Endpoint, policy, s.Config.Auth.EncryptionKey)
	userService := NewUserService(repos.User)
	projectService := NewProjectService(repos.Project)
	apiKeyService := NewAPIKeyService(repos.APIKey, repos.Project)

	deliveryConfig := config.NormalizeDeliveryConfig(s.Config.Delivery)
	webhookClient := webhook.NewClientWithPolicy(deliveryConfig, nil, policy)
	metricsEnabled := s.Config != nil && s.Config.Observability != nil && s.Config.Observability.Metrics.Enabled
	serviceName := "cove"
	if s.Config != nil && s.Config.Observability != nil && s.Config.Observability.ServiceName != "" {
		serviceName = s.Config.Observability.ServiceName
	}
	deliveryMetrics := newDeliveryMetrics(s.Logger, metricsEnabled, serviceName)
	deliveryService := NewDeliveryService(
		repos.Delivery,
		repos.Outbox,
		endpointService,
		webhookClient,
		deliveryConfig,
		s.Logger,
		deliveryMetrics,
	)
	deliveryService.users = repos.User

	services := &Services{
		Job:          s.Job,
		Auth:         NewAuthService(s),
		User:         userService,
		Project:      projectService,
		APIKey:       apiKeyService,
		Endpoint:     endpointService,
		Event:        NewEventService(repos.Event, repos.Delivery),
		Subscription: NewSubscriptionService(repos.Subscription, endpointService),
		Delivery:     deliveryService,
		Overview:     NewOverviewService(repos.Overview, s.Cache),
		Outbox: NewOutboxDispatcher(
			repos.Outbox,
			deliveryService,
			s.Job,
			deliveryConfig,
			s.Logger,
			deliveryMetrics,
		),
	}

	// Expose the services on the server so middleware can resolve them without
	// changing the router or handler signatures.
	s.Services = services

	return services, nil
}

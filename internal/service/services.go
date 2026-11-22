package service

import (
	"backend/internal/config"
	"backend/internal/lib/job"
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
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	endpointService := NewEndpointService(repos.Endpoint, s.Config.Auth.EncryptionKey)
	userService := NewUserService(repos.User)
	projectService := NewProjectService(repos.Project)
	apiKeyService := NewAPIKeyService(repos.APIKey, repos.Project)

	deliveryConfig := config.NormalizeDeliveryConfig(s.Config.Delivery)
	webhookClient := webhook.NewClient(deliveryConfig, nil)
	deliveryService := NewDeliveryService(
		repos.Delivery,
		repos.Outbox,
		endpointService,
		webhookClient,
		deliveryConfig,
		s.Logger,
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
		Outbox: NewOutboxDispatcher(
			repos.Outbox,
			deliveryService,
			s.Job,
			deliveryConfig,
			s.Logger,
		),
	}

	// Expose the services on the server so middleware can resolve them without
	// changing the router or handler signatures.
	s.Services = services

	return services, nil
}

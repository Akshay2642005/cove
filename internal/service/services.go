package service

import (
	"backend/internal/lib/job"
	"backend/internal/repository"
	"backend/internal/server"
)

type Services struct {
	Auth         *AuthService
	Job          *job.JobService
	Endpoint     *EndpointService
	Event        *EventService
	Subscription *SubscriptionService
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	endpointService := NewEndpointService(repos.Endpoint, s.Config.Auth.EncryptionKey)

	return &Services{
		Job:          s.Job,
		Auth:         NewAuthService(s),
		Endpoint:     endpointService,
		Event:        NewEventService(repos.Event, repos.Delivery),
		Subscription: NewSubscriptionService(repos.Subscription, endpointService),
	}, nil
}

package repository

import "backend/internal/server"

type Repositories struct {
	User         *UserRepository
	Project      *ProjectRepository
	APIKey       *APIKeyRepository
	Endpoint     *EndpointRepository
	Event        *EventRepository
	Subscription *SubscriptionRepository
	Delivery     *DeliveryRepository
	Outbox       *OutboxRepository
	Overview     *OverviewRepository
}

func NewRepositories(s *server.Server) *Repositories {
	return &Repositories{
		User:         NewUserRepository(s.DB.Pool),
		Project:      NewProjectRepository(s.DB.Pool),
		APIKey:       NewAPIKeyRepository(s.DB.Pool),
		Endpoint:     NewEndpointRepository(s.DB.Pool),
		Event:        NewEventRepository(s.DB.Pool),
		Subscription: NewSubscriptionRepository(s.DB.Pool),
		Delivery:     NewDeliveryRepository(s.DB.Pool),
		Outbox:       NewOutboxRepository(s.DB.Pool),
		Overview:     NewOverviewRepository(s.DB.Pool),
	}
}

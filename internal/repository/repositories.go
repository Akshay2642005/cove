package repository

import "backend/internal/server"

type Repositories struct {
	Endpoint     *EndpointRepository
	Event        *EventRepository
	Subscription *SubscriptionRepository
	Delivery     *DeliveryRepository
}

func NewRepositories(s *server.Server) *Repositories {
	return &Repositories{
		Endpoint:     NewEndpointRepository(s.DB.Pool),
		Event:        NewEventRepository(s.DB.Pool),
		Subscription: NewSubscriptionRepository(s.DB.Pool),
		Delivery:     NewDeliveryRepository(s.DB.Pool),
	}
}

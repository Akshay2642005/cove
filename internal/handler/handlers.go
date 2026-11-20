package handler

import (
	"backend/internal/server"
	"backend/internal/service"
)

type Handlers struct {
	Health       *HealthHandler
	Endpoint     *EndpointHandler
	Event        *EventHandler
	Subscription *SubscriptionHandler
}

func NewHandlers(s *server.Server, services *service.Services) *Handlers {
	return &Handlers{
		Health:       NewHealthHandler(s),
		Endpoint:     NewEndpointHandler(s, services.Endpoint),
		Event:        NewEventHandler(s, services.Event),
		Subscription: NewSubscriptionHandler(s, services.Subscription),
	}
}

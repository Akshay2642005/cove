package repository

import "backend/internal/server"

type Repositories struct {
	Endpoint *EndpointRepository
}

func NewRepositories(s *server.Server) *Repositories {
	return &Repositories{
		Endpoint: NewEndpointRepository(s.DB.Pool),
	}
}

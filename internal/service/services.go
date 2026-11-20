package service

import (
	"backend/internal/lib/job"
	"backend/internal/repository"
	"backend/internal/server"
)

type Services struct {
	Auth     *AuthService
	Job      *job.JobService
	Endpoint *EndpointService
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	return &Services{
		Job:      s.Job,
		Auth:     NewAuthService(s),
		Endpoint: NewEndpointService(repos.Endpoint, s.Config.Auth.EncryptionKey),
	}, nil
}

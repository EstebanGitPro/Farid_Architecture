package handlers

import (
	"github.com/EstebanGitPro/motogo-backend/core/ports"
)

type handler struct {
	personService ports.Service
}

func New(service ports.Service) *handler {
	return &handler{
		personService: service,
	}
}

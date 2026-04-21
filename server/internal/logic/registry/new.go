package registry

import "DockPad/internal/service"

type Registry struct {
	SVC *service.Service
}

func New() *Registry {
	return &Registry{
		SVC: service.SVC,
	}
}
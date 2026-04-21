package docker

import "DockPad/internal/service"

type Docker struct {
	SVC *service.Service
}

func New() *Docker {
	return &Docker{
		SVC: service.SVC,
	}
}

package containers

import "DockPad/internal/service"

type Containers struct {
	SVC *service.Service
}

func New() *Containers {
	return &Containers{
		SVC: service.SVC,
	}
}
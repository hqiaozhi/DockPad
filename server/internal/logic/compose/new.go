package compose

import "DockPad/internal/service"

type Compose struct {
	SVC *service.Service
}

func New() *Compose {
	return &Compose{
		SVC: service.SVC,
	}
}
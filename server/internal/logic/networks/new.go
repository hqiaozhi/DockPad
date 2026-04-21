package networks

import "DockPad/internal/service"

type Networks struct {
	SVC *service.Service
}

func New() *Networks {
	return &Networks{
		SVC: service.SVC,
	}
}
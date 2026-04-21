package system

import "DockPad/internal/service"

type System struct {
	SVC *service.Service
}

func New() *System {
	return &System{
		SVC: service.SVC,
	}
}
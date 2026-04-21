package images

import "DockPad/internal/service"

type Images struct {
	SVC *service.Service
}

func New() *Images {
	return &Images{
		SVC: service.SVC,
	}
}
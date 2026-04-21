package volumes

import "DockPad/internal/service"

type Volumes struct {
	SVC *service.Service
}

func New() *Volumes {
	return &Volumes{
		SVC: service.SVC,
	}
}
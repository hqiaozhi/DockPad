package dockerservice

import "DockPad/internal/service"

type DockerService struct {
	SVC *service.Service
}

func New() *DockerService {
	return &DockerService{
		SVC: service.SVC,
	}
}
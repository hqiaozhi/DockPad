package service

import (
	"DockPad/api/service"
	dockerserviceLogic "DockPad/internal/logic/dockerservice"
)

type ControllerV1 struct {
	logic *dockerserviceLogic.DockerService
}

func NewV1() service.IServiceV1 {
	return &ControllerV1{
		logic: dockerserviceLogic.New(),
	}
}

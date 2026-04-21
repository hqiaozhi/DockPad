package containers

import (
	"DockPad/api/containers"
	containersLogic "DockPad/internal/logic/containers"
)

type ControllerV1 struct {
	logic *containersLogic.Containers
}

func NewV1() containers.IContainersV1 {
	return &ControllerV1{
		logic: containersLogic.New(),
	}
}

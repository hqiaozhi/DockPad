package docker

import (
	"DockPad/api/docker"
	dockerLogic "DockPad/internal/logic/docker"
)

type ControllerV1 struct {
	logic *dockerLogic.Docker
}

func NewV1() docker.IDockerV1 {
	return &ControllerV1{
		logic: dockerLogic.New(),
	}
}

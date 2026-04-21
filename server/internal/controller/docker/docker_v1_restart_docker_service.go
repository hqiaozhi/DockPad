package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) RestartDockerService(ctx context.Context, req *v1.RestartDockerServiceReq) (res *v1.RestartDockerServiceRes, err error) {
	err = c.dockerLogic.RestartDockerService()
	return
}

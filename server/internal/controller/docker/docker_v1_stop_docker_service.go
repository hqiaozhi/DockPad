package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) StopDockerService(ctx context.Context, req *v1.StopDockerServiceReq) (res *v1.StopDockerServiceRes, err error) {
	err = c.dockerLogic.StopDockerService()
	return
}

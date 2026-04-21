package service

import (
	"context"

	"DockPad/api/service/v1"
)

func (c *ControllerV1) DockerService(ctx context.Context, req *v1.DockerServiceReq) (res *v1.DockerServiceRes, err error) {
	err = c.logic.StartDockerService()
	return
}
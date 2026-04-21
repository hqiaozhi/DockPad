package service

import (
	"context"

	"DockPad/api/service/v1"
)

func (c *ControllerV1) RestartDockerService(ctx context.Context, req *v1.RestartDockerServiceReq) (res *v1.RestartDockerServiceRes, err error) {
	err = c.logic.RestartDockerService()
	return
}
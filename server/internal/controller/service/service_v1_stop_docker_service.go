package service

import (
	"context"

	"DockPad/api/service/v1"
)

func (c *ControllerV1) StopDockerService(ctx context.Context, req *v1.StopDockerServiceReq) (res *v1.StopDockerServiceRes, err error) {
	err = c.logic.StopDockerService()
	return
}
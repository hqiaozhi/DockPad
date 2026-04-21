package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) StopContainer(ctx context.Context, req *v1.StopContainerReq) (res *v1.StopContainerRes, err error) {
	err = c.dockerLogic.StopContainer(ctx, req.Id)
	return
}

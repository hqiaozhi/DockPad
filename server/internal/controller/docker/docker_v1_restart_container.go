package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) RestartContainer(ctx context.Context, req *v1.RestartContainerReq) (res *v1.RestartContainerRes, err error) {
	err = c.dockerLogic.RestartContainer(ctx, req.Id)
	return
}

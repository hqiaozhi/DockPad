package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) StopCompose(ctx context.Context, req *v1.StopComposeReq) (res *v1.StopComposeRes, err error) {
	err = c.dockerLogic.StopCompose(ctx, req.Name)
	return
}

package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) StartCompose(ctx context.Context, req *v1.StartComposeReq) (res *v1.StartComposeRes, err error) {
	err = c.dockerLogic.StartCompose(ctx, req.Name)
	return
}

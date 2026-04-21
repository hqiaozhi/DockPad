package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) DownCompose(ctx context.Context, req *v1.DownComposeReq) (res *v1.DownComposeRes, err error) {
	err = c.dockerLogic.DownCompose(ctx, req.Name)
	return
}

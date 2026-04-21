package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) RemoveCompose(ctx context.Context, req *v1.RemoveComposeReq) (res *v1.RemoveComposeRes, err error) {
	err = c.dockerLogic.RemoveCompose(ctx, req.Name)
	return
}

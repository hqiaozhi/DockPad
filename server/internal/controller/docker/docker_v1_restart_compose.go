package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) RestartCompose(ctx context.Context, req *v1.RestartComposeReq) (res *v1.RestartComposeRes, err error) {
	err = c.dockerLogic.RestartCompose(ctx, req.Name)
	return
}

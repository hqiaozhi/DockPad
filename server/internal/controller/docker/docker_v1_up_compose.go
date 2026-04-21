package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) UpCompose(ctx context.Context, req *v1.UpComposeReq) (res *v1.UpComposeRes, err error) {
	err = c.dockerLogic.UpCompose(ctx, req.YamlPath)
	return
}

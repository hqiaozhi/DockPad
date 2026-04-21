package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) PullImage(ctx context.Context, req *v1.PullImageReq) (res *v1.PullImageRes, err error) {
	err = c.dockerLogic.PullImage(ctx, req.Image)
	return
}

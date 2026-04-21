package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) PushImage(ctx context.Context, req *v1.PushImageReq) (res *v1.PushImageRes, err error) {
	err = c.dockerLogic.PushImage(ctx, req.Image)
	return
}

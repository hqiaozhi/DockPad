package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) RemoveImage(ctx context.Context, req *v1.RemoveImageReq) (res *v1.RemoveImageRes, err error) {
	err = c.dockerLogic.RemoveImage(ctx, req.Name)
	return
}

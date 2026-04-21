package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) TagImage(ctx context.Context, req *v1.TagImageReq) (res *v1.TagImageRes, err error) {
	err = c.dockerLogic.TagImage(ctx, req.Name, req.Target)
	return
}

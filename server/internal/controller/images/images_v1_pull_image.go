package images

import (
	"context"

	"DockPad/api/images/v1"
)

func (c *ControllerV1) PullImage(ctx context.Context, req *v1.PullImageReq) (res *v1.PullImageRes, err error) {
	err = c.logic.PullImage(ctx, req.Image)
	return
}
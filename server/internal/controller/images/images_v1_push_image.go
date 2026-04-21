package images

import (
	"context"

	"DockPad/api/images/v1"
)

func (c *ControllerV1) PushImage(ctx context.Context, req *v1.PushImageReq) (res *v1.PushImageRes, err error) {
	err = c.logic.PushImage(ctx, req.Image)
	return
}
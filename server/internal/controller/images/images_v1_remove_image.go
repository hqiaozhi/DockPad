package images

import (
	"context"

	"DockPad/api/images/v1"
)

func (c *ControllerV1) RemoveImage(ctx context.Context, req *v1.RemoveImageReq) (res *v1.RemoveImageRes, err error) {
	err = c.logic.RemoveImage(ctx, req.Name)
	return
}
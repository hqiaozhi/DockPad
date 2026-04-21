package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

func (c *ControllerV1) RemoveCompose(ctx context.Context, req *v1.RemoveComposeReq) (res *v1.RemoveComposeRes, err error) {
	err = c.logic.RemoveCompose(ctx, req.Name)
	return
}
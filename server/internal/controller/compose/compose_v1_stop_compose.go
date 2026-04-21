package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

func (c *ControllerV1) StopCompose(ctx context.Context, req *v1.StopComposeReq) (res *v1.StopComposeRes, err error) {
	err = c.logic.StopCompose(ctx, req.Name)
	return
}
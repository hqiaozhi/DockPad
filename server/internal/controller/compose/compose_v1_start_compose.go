package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

func (c *ControllerV1) StartCompose(ctx context.Context, req *v1.StartComposeReq) (res *v1.StartComposeRes, err error) {
	err = c.logic.StartCompose(ctx, req.Name)
	return
}
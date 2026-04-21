package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

func (c *ControllerV1) DownCompose(ctx context.Context, req *v1.DownComposeReq) (res *v1.DownComposeRes, err error) {
	err = c.logic.DownCompose(ctx, req.Name)
	return
}
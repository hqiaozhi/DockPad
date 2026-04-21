package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

func (c *ControllerV1) RestartCompose(ctx context.Context, req *v1.RestartComposeReq) (res *v1.RestartComposeRes, err error) {
	err = c.logic.RestartCompose(ctx, req.Name)
	return
}
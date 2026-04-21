package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

func (c *ControllerV1) UpCompose(ctx context.Context, req *v1.UpComposeReq) (res *v1.UpComposeRes, err error) {
	err = c.logic.UpCompose(ctx, req.YamlPath)
	return
}
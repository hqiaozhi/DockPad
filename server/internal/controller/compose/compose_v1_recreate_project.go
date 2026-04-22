package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) RecreateProject(ctx context.Context, req *composev1.RecreateProjectReq) (res *composev1.RecreateProjectRes, err error) {
	err = c.logic.RecreateProject(ctx, req.YamlPath)
	return
}

package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) StopProject(ctx context.Context, req *composev1.StopProjectReq) (res *composev1.StopProjectRes, err error) {
	err = c.logic.StopProject(ctx, req.Name, req.YamlPath)
	return
}
package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) DownProject(ctx context.Context, req *composev1.DownProjectReq) (res *composev1.DownProjectRes, err error) {
	err = c.logic.DownProject(ctx, req.Name, req.YamlPath)
	return
}

package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) StartProject(ctx context.Context, req *composev1.StartProjectReq) (res *composev1.StartProjectRes, err error) {
	err = c.logic.StartProject(ctx, req.Name, req.YamlPath)
	return
}

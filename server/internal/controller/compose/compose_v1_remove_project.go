package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) RemoveProject(ctx context.Context, req *composev1.RemoveProjectReq) (res *composev1.RemoveProjectRes, err error) {
	err = c.logic.RemoveProject(ctx, req.Name, req.YamlPath)
	return
}

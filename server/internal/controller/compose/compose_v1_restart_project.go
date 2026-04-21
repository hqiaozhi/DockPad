package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) RestartProject(ctx context.Context, req *composev1.RestartProjectReq) (res *composev1.RestartProjectRes, err error) {
	err = c.logic.RestartProject(ctx, req.Name, req.YamlPath)
	return
}

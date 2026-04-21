package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) UpProject(ctx context.Context, req *composev1.UpProjectReq) (res *composev1.UpProjectRes, err error) {
	err = c.logic.UpProject(ctx, req.YamlPath)
	return
}

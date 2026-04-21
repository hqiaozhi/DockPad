package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

func (c *ControllerV1) GetComposeProjects(ctx context.Context, req *v1.GetComposeProjectsReq) (res *v1.GetComposeProjectsRes, err error) {
	result, err := c.logic.GetComposeProjects(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.GetComposeProjectsRes{List: result.List}, nil
}
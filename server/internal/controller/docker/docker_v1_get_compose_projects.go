package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) GetComposeProjects(ctx context.Context, req *v1.GetComposeProjectsReq) (res *v1.GetComposeProjectsRes, err error) {
	result, err := c.dockerLogic.GetComposeProjects(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.GetComposeProjectsRes{List: result.List}, nil
}

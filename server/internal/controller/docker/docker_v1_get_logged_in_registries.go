package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) GetLoggedInRegistries(ctx context.Context, req *v1.GetLoggedInRegistriesReq) (res *v1.GetLoggedInRegistriesRes, err error) {
	result, err := c.dockerLogic.GetLoggedInRegistries(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.GetLoggedInRegistriesRes{List: result.List}, nil
}

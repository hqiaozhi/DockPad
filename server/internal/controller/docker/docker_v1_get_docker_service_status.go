package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) GetDockerServiceStatus(ctx context.Context, req *v1.GetDockerServiceStatusReq) (res *v1.GetDockerServiceStatusRes, err error) {
	status, err := c.dockerLogic.GetDockerServiceStatus()
	if err != nil {
		return nil, err
	}

	return &v1.GetDockerServiceStatusRes{Status: status}, nil
}

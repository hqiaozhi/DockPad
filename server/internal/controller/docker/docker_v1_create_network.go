package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) CreateNetwork(ctx context.Context, req *v1.CreateNetworkReq) (res *v1.CreateNetworkRes, err error) {
	networkID, err := c.dockerLogic.CreateNetwork(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	return &v1.CreateNetworkRes{NetworkID: networkID}, nil
}

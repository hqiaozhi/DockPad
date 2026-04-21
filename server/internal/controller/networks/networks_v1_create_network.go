package networks

import (
	"context"

	"DockPad/api/networks/v1"
)

func (c *ControllerV1) CreateNetwork(ctx context.Context, req *v1.CreateNetworkReq) (res *v1.CreateNetworkRes, err error) {
	networkID, err := c.logic.CreateNetwork(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	return &v1.CreateNetworkRes{NetworkID: networkID}, nil
}
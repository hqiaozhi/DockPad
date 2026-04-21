package networks

import (
	"context"

	"DockPad/api/networks/v1"
)

func (c *ControllerV1) GetNetwork(ctx context.Context, req *v1.GetNetworkReq) (res *v1.GetNetworkRes, err error) {
	result, err := c.logic.GetNetwork(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &v1.GetNetworkRes{
		NetworkItem: v1.NetworkItem{
			Name:    result.Name,
			ID:      result.ID,
			Driver:  result.Driver,
			Scope:   result.Scope,
			Subnet:  result.Subnet,
			Gateway: result.Gateway,
		},
	}, nil
}
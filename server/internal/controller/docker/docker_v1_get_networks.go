package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) GetNetworks(ctx context.Context, req *v1.GetNetworksReq) (res *v1.GetNetworksRes, err error) {
	result, err := c.dockerLogic.GetNetworks(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]v1.NetworkItem, len(result.List))
	for i := 0; i < len(result.List); i++ {
		list[i] = v1.NetworkItem{
			Name:    result.List[i].Name,
			ID:      result.List[i].ID,
			Driver:  result.List[i].Driver,
			Scope:   result.List[i].Scope,
			Subnet:  result.List[i].Subnet,
			Gateway: result.List[i].Gateway,
		}
	}

	return &v1.GetNetworksRes{List: list}, nil
}

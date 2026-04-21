package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) RemoveNetwork(ctx context.Context, req *v1.RemoveNetworkReq) (res *v1.RemoveNetworkRes, err error) {
	err = c.dockerLogic.RemoveNetwork(ctx, req.Id)
	return
}

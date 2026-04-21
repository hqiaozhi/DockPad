package networks

import (
	"context"

	"DockPad/api/networks/v1"
)

func (c *ControllerV1) RemoveNetwork(ctx context.Context, req *v1.RemoveNetworkReq) (res *v1.RemoveNetworkRes, err error) {
	err = c.logic.RemoveNetwork(ctx, req.Id)
	return
}
package containers

import (
	"context"

	"DockPad/api/containers/v1"
)

func (c *ControllerV1) RestartContainer(ctx context.Context, req *v1.RestartContainerReq) (res *v1.RestartContainerRes, err error) {
	err = c.logic.RestartContainer(ctx, req.Id)
	return
}
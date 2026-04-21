package containers

import (
	"context"

	"DockPad/api/containers/v1"
)

func (c *ControllerV1) StopContainer(ctx context.Context, req *v1.StopContainerReq) (res *v1.StopContainerRes, err error) {
	err = c.logic.StopContainer(ctx, req.Id)
	return
}
package containers

import (
	"context"

	"DockPad/api/containers/v1"
)

func (c *ControllerV1) StartContainer(ctx context.Context, req *v1.StartContainerReq) (res *v1.StartContainerRes, err error) {
	err = c.logic.StartContainer(ctx, req.Id)
	return
}
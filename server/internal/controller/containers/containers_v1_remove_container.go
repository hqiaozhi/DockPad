package containers

import (
	"context"

	"DockPad/api/containers/v1"
)

func (c *ControllerV1) RemoveContainer(ctx context.Context, req *v1.RemoveContainerReq) (res *v1.RemoveContainerRes, err error) {
	err = c.logic.RemoveContainer(ctx, req.Id)
	return
}
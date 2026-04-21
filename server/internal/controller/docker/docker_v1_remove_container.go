package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) RemoveContainer(ctx context.Context, req *v1.RemoveContainerReq) (res *v1.RemoveContainerRes, err error) {
	err = c.dockerLogic.RemoveContainer(ctx, req.Id)
	return
}

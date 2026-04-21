package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) RemoveVolume(ctx context.Context, req *v1.RemoveVolumeReq) (res *v1.RemoveVolumeRes, err error) {
	err = c.dockerLogic.RemoveVolume(ctx, req.Name)
	return
}

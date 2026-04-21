package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) RemoveRegistryMirror(ctx context.Context, req *v1.RemoveRegistryMirrorReq) (res *v1.RemoveRegistryMirrorRes, err error) {
	err = c.dockerLogic.RemoveRegistryMirror(ctx, req.Mirror)
	return
}

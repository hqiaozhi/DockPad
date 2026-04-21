package docker

import (
	"context"

	"DockPad/api/docker/v1"
	dockerLogic "DockPad/internal/logic/docker"
)

func (c *ControllerV1) AddRegistryMirrors(ctx context.Context, req *v1.AddRegistryMirrorsReq) (res *v1.AddRegistryMirrorsRes, err error) {
	err = c.dockerLogic.AddRegistryMirrors(ctx, dockerLogic.AddRegistryMirrorReq{
		Mirrors:  req.Mirrors,
		Insecure: req.Insecure,
	})
	return
}

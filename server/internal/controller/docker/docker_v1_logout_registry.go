package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) LogoutRegistry(ctx context.Context, req *v1.LogoutRegistryReq) (res *v1.LogoutRegistryRes, err error) {
	err = c.dockerLogic.LogoutRegistry(ctx, req.ServerAddress)
	return
}

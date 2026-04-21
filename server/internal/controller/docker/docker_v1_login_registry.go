package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) LoginRegistry(ctx context.Context, req *v1.LoginRegistryReq) (res *v1.LoginRegistryRes, err error) {
	err = c.dockerLogic.LoginRegistry(ctx, req.Username, req.Password, req.ServerAddress)
	return
}

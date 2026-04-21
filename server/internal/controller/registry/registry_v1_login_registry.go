package registry

import (
	"context"

	"DockPad/api/registry/v1"
)

func (c *ControllerV1) LoginRegistry(ctx context.Context, req *v1.LoginRegistryReq) (res *v1.LoginRegistryRes, err error) {
	err = c.logic.LoginRegistry(ctx, req.Username, req.Password, req.ServerAddress)
	return
}
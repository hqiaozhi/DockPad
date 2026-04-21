package registry

import (
	"context"

	"DockPad/api/registry/v1"
)

func (c *ControllerV1) LogoutRegistry(ctx context.Context, req *v1.LogoutRegistryReq) (res *v1.LogoutRegistryRes, err error) {
	err = c.logic.LogoutRegistry(ctx, req.ServerAddress)
	return
}
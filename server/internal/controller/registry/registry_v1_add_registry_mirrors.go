package registry

import (
	"context"

	v1 "DockPad/api/registry/v1"
	registryLogic "DockPad/internal/logic/registry"
)

func (c *ControllerV1) AddRegistryMirrors(ctx context.Context, req *v1.AddRegistryMirrorsReq) (res *v1.AddRegistryMirrorsRes, err error) {
	err = c.logic.AddRegistryMirrors(ctx, registryLogic.AddRegistryMirrorReq{
		Mirrors:  req.Mirrors,
		Insecure: req.Insecure,
	})
	return
}

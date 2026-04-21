package registry

import (
	"context"

	v1 "DockPad/api/registry/v1"
	registryLogic "DockPad/internal/logic/registry"
)

func (c *ControllerV1) SetRegistryMirrors(ctx context.Context, req *v1.SetRegistryMirrorsReq) (res *v1.SetRegistryMirrorsRes, err error) {
	mirrors := make([]registryLogic.RegistryMirrorItem, len(req.Mirrors))
	for i := range req.Mirrors {
		mirrors[i] = registryLogic.RegistryMirrorItem{
			URL:      req.Mirrors[i].URL,
			Insecure: req.Mirrors[i].Insecure,
		}
	}

	err = c.logic.SetRegistryMirrors(ctx, mirrors)
	return
}

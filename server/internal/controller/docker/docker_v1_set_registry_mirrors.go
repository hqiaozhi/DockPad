package docker

import (
	"context"

	"DockPad/api/docker/v1"
	dockerLogic "DockPad/internal/logic/docker"
)

func (c *ControllerV1) SetRegistryMirrors(ctx context.Context, req *v1.SetRegistryMirrorsReq) (res *v1.SetRegistryMirrorsRes, err error) {
	mirrors := make([]dockerLogic.RegistryMirrorItem, len(req.Mirrors))
	for i := 0; i < len(req.Mirrors); i++ {
		mirrors[i] = dockerLogic.RegistryMirrorItem{
			URL:      req.Mirrors[i].URL,
			Insecure: req.Mirrors[i].Insecure,
		}
	}
	err = c.dockerLogic.SetRegistryMirrors(ctx, mirrors)
	return
}

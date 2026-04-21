package registry

import (
	"context"

	"DockPad/api/registry/v1"
)

func (c *ControllerV1) RemoveRegistryMirror(ctx context.Context, req *v1.RemoveRegistryMirrorReq) (res *v1.RemoveRegistryMirrorRes, err error) {
	err = c.logic.RemoveRegistryMirror(ctx, req.Mirror)
	return
}
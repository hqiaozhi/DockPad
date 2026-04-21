package volumes

import (
	"context"

	"DockPad/api/volumes/v1"
)

func (c *ControllerV1) RemoveVolume(ctx context.Context, req *v1.RemoveVolumeReq) (res *v1.RemoveVolumeRes, err error) {
	err = c.logic.RemoveVolume(ctx, req.Name)
	return
}
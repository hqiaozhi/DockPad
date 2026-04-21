package volumes

import (
	"context"

	"DockPad/api/volumes/v1"
)

func (c *ControllerV1) CreateVolume(ctx context.Context, req *v1.CreateVolumeReq) (res *v1.CreateVolumeRes, err error) {
	volumeName, err := c.logic.CreateVolume(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	return &v1.CreateVolumeRes{VolumeName: volumeName}, nil
}
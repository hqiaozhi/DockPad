package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) CreateVolume(ctx context.Context, req *v1.CreateVolumeReq) (res *v1.CreateVolumeRes, err error) {
	volumeName, err := c.dockerLogic.CreateVolume(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	return &v1.CreateVolumeRes{VolumeName: volumeName}, nil
}

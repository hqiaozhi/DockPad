package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) GetVolume(ctx context.Context, req *v1.GetVolumeReq) (res *v1.GetVolumeRes, err error) {
	result, err := c.dockerLogic.GetVolume(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	return &v1.GetVolumeRes{
		VolumeItem: v1.VolumeItem{
			Name:       result.Name,
			Driver:     result.Driver,
			Mountpoint: result.Mountpoint,
			Labels:     result.Labels,
		},
	}, nil
}

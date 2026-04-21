package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) GetVolumes(ctx context.Context, req *v1.GetVolumesReq) (res *v1.GetVolumesRes, err error) {
	result, err := c.dockerLogic.GetVolumes(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]v1.VolumeItem, len(result.List))
	for i := 0; i < len(result.List); i++ {
		list[i] = v1.VolumeItem{
			Name:       result.List[i].Name,
			Driver:     result.List[i].Driver,
			Mountpoint: result.List[i].Mountpoint,
			Labels:     result.List[i].Labels,
		}
	}

	return &v1.GetVolumesRes{List: list}, nil
}

package docker

import (
	"context"
)

type VolumesResponse struct {
	List []VolumeItem
}

type VolumeItem struct {
	Name       string
	Driver     string
	Mountpoint string
	Labels     map[string]string
}

func (d *Docker) GetVolumes(ctx context.Context) (res *VolumesResponse, err error) {
	volumes, err := d.SVC.DockerService.ListVolumes(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]VolumeItem, len(volumes))
	for i := 0; i < len(volumes); i++ {
		list[i] = VolumeItem{
			Name:       volumes[i].Name,
			Driver:     volumes[i].Driver,
			Mountpoint: volumes[i].Mountpoint,
			Labels:     volumes[i].Labels,
		}
	}

	return &VolumesResponse{List: list}, nil
}

func (d *Docker) GetVolume(ctx context.Context, name string) (res *VolumeItem, err error) {
	volume, err := d.SVC.DockerService.InspectVolume(ctx, name)
	if err != nil {
		return nil, err
	}

	return &VolumeItem{
		Name:       volume.Name,
		Driver:     volume.Driver,
		Mountpoint: volume.Mountpoint,
		Labels:     volume.Labels,
	}, nil
}

func (d *Docker) CreateVolume(ctx context.Context, name string) (volumeName string, err error) {
	return d.SVC.DockerService.CreateVolume(ctx, name)
}

func (d *Docker) RemoveVolume(ctx context.Context, volumeName string) error {
	return d.SVC.DockerService.RemoveVolume(ctx, volumeName)
}

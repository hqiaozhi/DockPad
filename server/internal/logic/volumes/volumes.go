package volumes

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

func (v *Volumes) GetVolumes(ctx context.Context) (res *VolumesResponse, err error) {
	volumes, err := v.SVC.DockerService.ListVolumes(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]VolumeItem, len(volumes))
	for idx := range volumes {
		list[idx] = VolumeItem{
			Name:       volumes[idx].Name,
			Driver:     volumes[idx].Driver,
			Mountpoint: volumes[idx].Mountpoint,
			Labels:     volumes[idx].Labels,
		}
	}

	return &VolumesResponse{List: list}, nil
}

func (v *Volumes) GetVolume(ctx context.Context, name string) (res *VolumeItem, err error) {
	volume, err := v.SVC.DockerService.InspectVolume(ctx, name)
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

func (v *Volumes) CreateVolume(ctx context.Context, name string) (volumeName string, err error) {
	return v.SVC.DockerService.CreateVolume(ctx, name)
}

func (v *Volumes) RemoveVolume(ctx context.Context, volumeName string) error {
	return v.SVC.DockerService.RemoveVolume(ctx, volumeName)
}
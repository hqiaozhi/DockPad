package docker

import (
	"context"

	"github.com/moby/moby/client"
)

func (s *DockerService) ListVolumes(ctx context.Context) ([]VolumesRes, error) {
	var resp []VolumesRes
	volumes, err := s.Client.VolumeList(ctx, client.VolumeListOptions{})
	if err != nil {
		return nil, err
	}
	for _, v := range volumes.Items {
		resp = append(resp, VolumesRes{
			Name:       v.Name,
			Driver:     v.Driver,
			Mountpoint: v.Mountpoint,
			Labels:     v.Labels,
		})
	}
	return resp, nil
}

// CreateVolume 创建卷
func (s *DockerService) CreateVolume(ctx context.Context, name string) (string, error) {
	resp, err := s.Client.VolumeCreate(ctx, client.VolumeCreateOptions{Name: name})
	if err != nil {
		return "", err
	}
	return resp.Volume.Name, nil
}

// RemoveVolume 删除卷
func (s *DockerService) RemoveVolume(ctx context.Context, volumeName string) error {
	_, err := s.Client.VolumeRemove(ctx, volumeName, client.VolumeRemoveOptions{})
	return err
}

// InspectVolume 查看卷详情
func (s *DockerService) InspectVolume(ctx context.Context, volumeName string) (VolumesRes, error) {
	v, err := s.Client.VolumeInspect(ctx, volumeName, client.VolumeInspectOptions{})
	if err != nil {
		return VolumesRes{}, err
	}

	return VolumesRes{
		Name:       v.Volume.Name,
		Driver:     v.Volume.Driver,
		Mountpoint: v.Volume.Mountpoint,
		Labels:     v.Volume.Labels,
	}, nil
}

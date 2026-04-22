package docker

import (
	"context"

	"github.com/moby/moby/client"
)

func (s *DockerService) GetSystemInfo(ctx context.Context) (SystemInfoRes, error) {
	info, err := s.Client.Info(ctx, client.InfoOptions{})
	if err != nil {
		return SystemInfoRes{}, err
	}

	usage, err := s.Client.DiskUsage(ctx, client.DiskUsageOptions{})
	if err != nil {
		return SystemInfoRes{}, err
	}

	networks, err := s.Client.NetworkList(ctx, client.NetworkListOptions{})
	if err != nil {
		return SystemInfoRes{}, err
	}

	return SystemInfoRes{
		ServerVersion:     info.Info.ServerVersion,
		KernelVersion:     info.Info.KernelVersion,
		OS:                info.Info.OperatingSystem,
		Architecture:      info.Info.Architecture,
		CPUs:              info.Info.NCPU,
		TotalMemory:       info.Info.MemTotal,
		DockerRootDir:     info.Info.DockerRootDir,
		Containers:        info.Info.Containers,
		RunningContainers: info.Info.ContainersRunning,
		PausedContainers:  info.Info.ContainersPaused,
		StoppedContainers: info.Info.ContainersStopped,
		Images:            info.Info.Images,
		Volumes:           len(usage.Volumes.Items),
		Networks:          len(networks.Items),
		BuildCache:        len(usage.BuildCache.Items),
	}, nil
}

// GetDiskUsage 获取磁盘使用情况
func (s *DockerService) GetDiskUsage(ctx context.Context) (DiskUsageRes, error) {
	usage, err := s.Client.DiskUsage(ctx, client.DiskUsageOptions{})
	if err != nil {
		return DiskUsageRes{}, err
	}

	return DiskUsageRes{
		LayersSize: usage.Containers.TotalCount,
		Containers: len(usage.Containers.Items),
		Images:     len(usage.Images.Items),
		Volumes:    len(usage.Volumes.Items),
		BuildCache: len(usage.BuildCache.Items),
	}, nil
}

// Ping 测试Docker连接
func (s *DockerService) Ping(ctx context.Context) error {
	_, err := s.Client.Ping(ctx, client.PingOptions{})
	return err
}

// GetVersion 获取Docker版本信息
func (s *DockerService) GetVersion(ctx context.Context) (VersionRes, error) {
	version, err := s.Client.ServerVersion(ctx, client.ServerVersionOptions{})
	if err != nil {
		return VersionRes{}, err
	}

	return VersionRes{
		Version:       version.Version,
		APIVersion:    version.APIVersion,
		MinAPIVersion: version.MinAPIVersion,
		Os:            version.Os,
		Arch:          version.Arch,
	}, nil
}

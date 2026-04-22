package system

import (
	"context"
)

type SystemInfoResponse struct {
	ServerVersion     string
	KernelVersion     string
	OS                string
	Architecture      string
	CPUs              int
	TotalMemory       int64
	DockerRootDir     string
	Containers        int
	RunningContainers int
	PausedContainers  int
	StoppedContainers int
	Images            int
	Volumes           int
	Networks          int
	BuildCache        int
}

func (s *System) GetSystemInfo(ctx context.Context) (res *SystemInfoResponse, err error) {
	info, err := s.SVC.DockerService.GetSystemInfo(ctx)
	if err != nil {
		return nil, err
	}

	return &SystemInfoResponse{
		ServerVersion:     info.ServerVersion,
		KernelVersion:     info.KernelVersion,
		OS:                info.OS,
		Architecture:      info.Architecture,
		CPUs:              info.CPUs,
		TotalMemory:       info.TotalMemory,
		DockerRootDir:     info.DockerRootDir,
		Containers:        info.Containers,
		RunningContainers: info.RunningContainers,
		PausedContainers:  info.PausedContainers,
		StoppedContainers: info.StoppedContainers,
		Images:            info.Images,
		Volumes:           info.Volumes,
		Networks:          info.Networks,
		BuildCache:        info.BuildCache,
	}, nil
}

type DiskUsageResponse struct {
	LayersSize int64
	Containers int
	Images     int
	Volumes    int
	BuildCache int
}

func (s *System) GetDiskUsage(ctx context.Context) (res *DiskUsageResponse, err error) {
	usage, err := s.SVC.DockerService.GetDiskUsage(ctx)
	if err != nil {
		return nil, err
	}

	return &DiskUsageResponse{
		LayersSize: usage.LayersSize,
		Containers: usage.Containers,
		Images:     usage.Images,
		Volumes:    usage.Volumes,
		BuildCache: usage.BuildCache,
	}, nil
}

type VersionResponse struct {
	Version       string
	APIVersion    string
	MinAPIVersion string
	Os            string
	Arch          string
}

func (s *System) GetVersion(ctx context.Context) (res *VersionResponse, err error) {
	version, err := s.SVC.DockerService.GetVersion(ctx)
	if err != nil {
		return nil, err
	}

	return &VersionResponse{
		Version:       version.Version,
		APIVersion:    version.APIVersion,
		MinAPIVersion: version.MinAPIVersion,
		Os:            version.Os,
		Arch:          version.Arch,
	}, nil
}

func (s *System) Ping(ctx context.Context) error {
	return s.SVC.DockerService.Ping(ctx)
}
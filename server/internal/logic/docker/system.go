package docker

import (
	"context"
)

type SystemInfoResponse struct {
	ServerVersion string
	KernelVersion string
	OS            string
	Architecture  string
	CPUs          int
	TotalMemory   int64
	DockerRootDir string
}

func (d *Docker) GetSystemInfo(ctx context.Context) (res *SystemInfoResponse, err error) {
	info, err := d.SVC.DockerService.GetSystemInfo(ctx)
	if err != nil {
		return nil, err
	}

	return &SystemInfoResponse{
		ServerVersion: info.ServerVersion,
		KernelVersion: info.KernelVersion,
		OS:            info.OS,
		Architecture:  info.Architecture,
		CPUs:          info.CPUs,
		TotalMemory:   info.TotalMemory,
		DockerRootDir: info.DockerRootDir,
	}, nil
}

type DiskUsageResponse struct {
	LayersSize int64
	Containers int
	Images     int
	Volumes    int
	BuildCache int
}

func (d *Docker) GetDiskUsage(ctx context.Context) (res *DiskUsageResponse, err error) {
	usage, err := d.SVC.DockerService.GetDiskUsage(ctx)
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

func (d *Docker) GetVersion(ctx context.Context) (res *VersionResponse, err error) {
	version, err := d.SVC.DockerService.GetVersion(ctx)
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

func (d *Docker) Ping(ctx context.Context) error {
	return d.SVC.DockerService.Ping(ctx)
}

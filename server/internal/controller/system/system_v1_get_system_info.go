package system

import (
	"context"

	"DockPad/api/system/v1"
)

func (c *ControllerV1) GetSystemInfo(ctx context.Context, req *v1.GetSystemInfoReq) (res *v1.GetSystemInfoRes, err error) {
	result, err := c.logic.GetSystemInfo(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.GetSystemInfoRes{
		ServerVersion:     result.ServerVersion,
		KernelVersion:     result.KernelVersion,
		OS:                result.OS,
		Architecture:      result.Architecture,
		CPUs:              result.CPUs,
		TotalMemory:       result.TotalMemory,
		DockerRootDir:     result.DockerRootDir,
		Containers:        result.Containers,
		RunningContainers: result.RunningContainers,
		PausedContainers:  result.PausedContainers,
		StoppedContainers: result.StoppedContainers,
		Images:            result.Images,
		Volumes:           result.Volumes,
		Networks:          result.Networks,
		BuildCache:        result.BuildCache,
	}, nil
}
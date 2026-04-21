package system

import (
	"context"

	"DockPad/api/system/v1"
)

func (c *ControllerV1) GetDiskUsage(ctx context.Context, req *v1.GetDiskUsageReq) (res *v1.GetDiskUsageRes, err error) {
	result, err := c.logic.GetDiskUsage(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.GetDiskUsageRes{
		LayersSize: result.LayersSize,
		Containers: result.Containers,
		Images:     result.Images,
		Volumes:    result.Volumes,
		BuildCache: result.BuildCache,
	}, nil
}
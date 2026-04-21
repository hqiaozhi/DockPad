// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package system

import (
	"context"

	"DockPad/api/system/v1"
)

type ISystemV1 interface {
	GetSystemInfo(ctx context.Context, req *v1.GetSystemInfoReq) (res *v1.GetSystemInfoRes, err error)
	GetDiskUsage(ctx context.Context, req *v1.GetDiskUsageReq) (res *v1.GetDiskUsageRes, err error)
	GetVersion(ctx context.Context, req *v1.GetVersionReq) (res *v1.GetVersionRes, err error)
	Ping(ctx context.Context, req *v1.PingReq) (res *v1.PingRes, err error)
}

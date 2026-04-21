// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package volumes

import (
	"context"

	"DockPad/api/volumes/v1"
)

type IVolumesV1 interface {
	GetVolumes(ctx context.Context, req *v1.GetVolumesReq) (res *v1.GetVolumesRes, err error)
	GetVolume(ctx context.Context, req *v1.GetVolumeReq) (res *v1.GetVolumeRes, err error)
	CreateVolume(ctx context.Context, req *v1.CreateVolumeReq) (res *v1.CreateVolumeRes, err error)
	RemoveVolume(ctx context.Context, req *v1.RemoveVolumeReq) (res *v1.RemoveVolumeRes, err error)
}

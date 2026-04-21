// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package images

import (
	"context"

	"DockPad/api/images/v1"
)

type IImagesV1 interface {
	GetImages(ctx context.Context, req *v1.GetImagesReq) (res *v1.GetImagesRes, err error)
	GetImage(ctx context.Context, req *v1.GetImageReq) (res *v1.GetImageRes, err error)
	RemoveImage(ctx context.Context, req *v1.RemoveImageReq) (res *v1.RemoveImageRes, err error)
	PullImage(ctx context.Context, req *v1.PullImageReq) (res *v1.PullImageRes, err error)
	PushImage(ctx context.Context, req *v1.PushImageReq) (res *v1.PushImageRes, err error)
	TagImage(ctx context.Context, req *v1.TagImageReq) (res *v1.TagImageRes, err error)
	SearchImage(ctx context.Context, req *v1.SearchImageReq) (res *v1.SearchImageRes, err error)
}

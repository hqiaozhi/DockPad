package images

import (
	"context"

	"DockPad/api/images/v1"
)

func (c *ControllerV1) GetImage(ctx context.Context, req *v1.GetImageReq) (res *v1.GetImageRes, err error) {
	result, err := c.logic.GetImage(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	return &v1.GetImageRes{
		ImageItem: v1.ImageItem{
			Repository: result.Repository,
			Tag:        result.Tag,
			ImageID:    result.ImageID,
			Size:       result.Size,
			Created:    result.Created,
		},
	}, nil
}
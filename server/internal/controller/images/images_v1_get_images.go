package images

import (
	"context"

	"DockPad/api/images/v1"
)

func (c *ControllerV1) GetImages(ctx context.Context, req *v1.GetImagesReq) (res *v1.GetImagesRes, err error) {
	result, err := c.logic.GetImages(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]v1.ImageItem, len(result.List))
	for i := range result.List {
		list[i] = v1.ImageItem{
			Repository: result.List[i].Repository,
			Tag:        result.List[i].Tag,
			ImageID:    result.List[i].ImageID,
			Size:       result.List[i].Size,
			Created:    result.List[i].Created,
		}
	}

	return &v1.GetImagesRes{List: list}, nil
}
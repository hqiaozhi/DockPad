package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) GetImages(ctx context.Context, req *v1.GetImagesReq) (res *v1.GetImagesRes, err error) {
	result, err := c.dockerLogic.GetImages(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]v1.ImageItem, len(result.List))
	for i := 0; i < len(result.List); i++ {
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

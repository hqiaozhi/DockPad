package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) SearchImage(ctx context.Context, req *v1.SearchImageReq) (res *v1.SearchImageRes, err error) {
	result, err := c.dockerLogic.SearchImage(ctx, req.Repository)
	if err != nil {
		return nil, err
	}

	list := make([]v1.ImageSearchItem, len(result))
	for i := 0; i < len(result); i++ {
		list[i] = v1.ImageSearchItem{
			Name:        result[i].Name,
			StarCount:   result[i].StarCount,
			IsOfficial:  result[i].IsOfficial,
			Description: result[i].Description,
		}
	}

	return &v1.SearchImageRes{List: list}, nil
}

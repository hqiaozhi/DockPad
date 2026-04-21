package images

import (
	"context"

	"DockPad/api/images/v1"
)

func (c *ControllerV1) SearchImage(ctx context.Context, req *v1.SearchImageReq) (res *v1.SearchImageRes, err error) {
	result, err := c.logic.SearchImage(ctx, req.Repository)
	if err != nil {
		return nil, err
	}

	list := make([]v1.ImageSearchItem, len(result))
	for i := range result {
		list[i] = v1.ImageSearchItem{
			Name:        result[i].Name,
			StarCount:   result[i].StarCount,
			IsOfficial:  result[i].IsOfficial,
			Description: result[i].Description,
		}
	}

	return &v1.SearchImageRes{List: list}, nil
}
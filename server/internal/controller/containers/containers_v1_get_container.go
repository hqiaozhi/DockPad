package containers

import (
	"context"

	v1 "DockPad/api/containers/v1"
)

func (c *ControllerV1) GetContainer(ctx context.Context, req *v1.GetContainerReq) (res *v1.GetContainerRes, err error) {
	result, err := c.logic.GetContainer(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &v1.GetContainerRes{
		Data: result,
	}, nil
}

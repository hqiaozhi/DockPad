package containers

import (
	"context"

	"DockPad/api/containers/v1"
)

func (c *ControllerV1) GetContainer(ctx context.Context, req *v1.GetContainerReq) (res *v1.GetContainerRes, err error) {
	result, err := c.logic.GetContainer(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &v1.GetContainerRes{
		ContainerItem: v1.ContainerItem{
			ID:      result.ID,
			Name:    result.Name,
			Image:   result.Image,
			Status:  result.Status,
			Ports:   result.Ports,
			Command: result.Command,
		},
	}, nil
}
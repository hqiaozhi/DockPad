package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) GetContainers(ctx context.Context, req *v1.GetContainersReq) (res *v1.GetContainersRes, err error) {
	result, err := c.dockerLogic.GetContainers(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]v1.ContainerItem, len(result.List))
	for i := 0; i < len(result.List); i++ {
		list[i] = v1.ContainerItem{
			ID:      result.List[i].ID,
			Name:    result.List[i].Name,
			Image:   result.List[i].Image,
			Status:  result.List[i].Status,
			Ports:   result.List[i].Ports,
			Command: result.List[i].Command,
		}
	}

	return &v1.GetContainersRes{List: list}, nil
}

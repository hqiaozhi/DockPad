package containers

import (
	"context"

	"DockPad/api/containers/v1"
)

func (c *ControllerV1) CreateContainer(ctx context.Context, req *v1.CreateContainerReq) (res *v1.CreateContainerRes, err error) {
	config := map[string]interface{}{
		"image": req.Image,
		"name":  req.Name,
		"ports": req.Ports,
		"env":   req.Env,
		"dir":   req.Dir,
	}

	containerID, err := c.logic.CreateContainer(ctx, config)
	if err != nil {
		return nil, err
	}

	return &v1.CreateContainerRes{ContainerID: containerID}, nil
}
package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) CreateContainer(ctx context.Context, req *v1.CreateContainerReq) (res *v1.CreateContainerRes, err error) {
	config := make(map[string]interface{})
	config["image"] = req.Image
	if req.Name != "" {
		config["name"] = req.Name
	}
	if req.Dir != "" {
		config["dir"] = req.Dir
	}
	if len(req.Ports) > 0 {
		config["ports"] = req.Ports
	}
	if len(req.Env) > 0 {
		config["env"] = req.Env
	}

	containerID, err := c.dockerLogic.CreateContainer(ctx, config)
	if err != nil {
		return nil, err
	}

	return &v1.CreateContainerRes{ContainerID: containerID}, nil
}

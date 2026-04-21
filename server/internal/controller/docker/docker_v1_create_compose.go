package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) CreateCompose(ctx context.Context, req *v1.CreateComposeReq) (res *v1.CreateComposeRes, err error) {
	config := make(map[string]interface{})
	if req.Name != "" {
		config["name"] = req.Name
	}

	projectName, err := c.dockerLogic.CreateCompose(ctx, req.DirPath, config)
	if err != nil {
		return nil, err
	}

	return &v1.CreateComposeRes{ProjectName: projectName}, nil
}

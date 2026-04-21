package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

func (c *ControllerV1) CreateCompose(ctx context.Context, req *v1.CreateComposeReq) (res *v1.CreateComposeRes, err error) {
	projectName, err := c.logic.CreateCompose(ctx, req.DirPath, map[string]interface{}{
		"name": req.Name,
	})
	if err != nil {
		return nil, err
	}

	return &v1.CreateComposeRes{ProjectName: projectName}, nil
}
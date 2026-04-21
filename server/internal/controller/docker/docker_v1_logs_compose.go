package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) LogsCompose(ctx context.Context, req *v1.LogsComposeReq) (res *v1.LogsComposeRes, err error) {
	logs, err := c.dockerLogic.LogsCompose(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	return &v1.LogsComposeRes{Logs: logs}, nil
}

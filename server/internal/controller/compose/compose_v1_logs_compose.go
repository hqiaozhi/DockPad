package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

func (c *ControllerV1) LogsCompose(ctx context.Context, req *v1.LogsComposeReq) (res *v1.LogsComposeRes, err error) {
	logs, err := c.logic.LogsCompose(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	return &v1.LogsComposeRes{Logs: logs}, nil
}
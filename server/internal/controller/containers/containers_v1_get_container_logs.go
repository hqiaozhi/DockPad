package containers

import (
	"context"

	"DockPad/api/containers/v1"
)

func (c *ControllerV1) GetContainerLogs(ctx context.Context, req *v1.GetContainerLogsReq) (res *v1.GetContainerLogsRes, err error) {
	logs, err := c.logic.GetContainerLogs(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &v1.GetContainerLogsRes{Logs: logs}, nil
}
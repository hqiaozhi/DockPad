package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) GetProjectLogs(ctx context.Context, req *composev1.GetProjectLogsReq) (res *composev1.GetProjectLogsRes, err error) {
	logs, err := c.logic.GetProjectLogs(ctx, req.Name, req.Tail, req.Since)
	if err != nil {
		return nil, err
	}

	return &composev1.GetProjectLogsRes{Logs: logs}, nil
}

package containers

import (
	"context"

	"DockPad/api/containers/v1"
)

func (c *ControllerV1) ExecContainer(ctx context.Context, req *v1.ExecContainerReq) (res *v1.ExecContainerRes, err error) {
	result, err := c.logic.ExecContainer(ctx, req.Id, req.Command)
	if err != nil {
		return nil, err
	}

	return &v1.ExecContainerRes{Message: result.(string)}, nil
}
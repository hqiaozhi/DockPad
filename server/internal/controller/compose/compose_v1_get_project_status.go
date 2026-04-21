package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) GetProjectStatus(ctx context.Context, req *composev1.GetProjectStatusReq) (res *composev1.GetProjectStatusRes, err error) {
	result, err := c.logic.GetProjectStatus(ctx, req.Name, req.YamlPath)
	if err != nil {
		return nil, err
	}

	return &composev1.GetProjectStatusRes{
		Name:     result.Name,
		Status:   result.Status,
		Services: nil,
	}, nil
}

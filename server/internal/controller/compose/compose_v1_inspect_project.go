package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) InspectProject(ctx context.Context, req *composev1.InspectProjectReq) (res *composev1.InspectProjectRes, err error) {
	result, err := c.logic.InspectProject(ctx, req.Name, req.YamlPath)
	if err != nil {
		return nil, err
	}

	return &composev1.InspectProjectRes{
		Name:         result.Name,
		WorkDir:      result.WorkDir,
		YamlPath:     result.YamlPath,
		ServiceCount: result.ServiceCount,
	}, nil
}

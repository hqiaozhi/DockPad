package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) ValidateYaml(ctx context.Context, req *composev1.ValidateYamlReq) (res *composev1.ValidateYamlRes, err error) {
	result, err := c.logic.ValidateYaml(ctx, req.YamlPath)
	if err != nil {
		return nil, err
	}

	return &composev1.ValidateYamlRes{
		Valid:    result.Valid,
		Errors:   result.Errors,
		Warnings: result.Warnings,
	}, nil
}

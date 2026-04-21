package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) ReadFile(ctx context.Context, req *composev1.ReadFileReq) (res *composev1.ReadFileRes, err error) {
	content, err := c.logic.ReadFile(ctx, req.FilePath)
	if err != nil {
		return nil, err
	}

	return &composev1.ReadFileRes{Content: content}, nil
}

package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
	"DockPad/internal/service/compose"
)

func (c *ControllerV1) UpdateFile(ctx context.Context, req *composev1.UpdateFileReq) (res *composev1.UpdateFileRes, err error) {
	err = c.logic.UpdateFile(ctx, compose.UpdateFileReq{
		FilePath: req.FilePath,
		Content:  req.Content,
	})
	return
}

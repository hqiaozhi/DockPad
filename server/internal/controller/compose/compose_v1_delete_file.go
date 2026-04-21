package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
	"DockPad/internal/service/compose"
)

func (c *ControllerV1) DeleteFile(ctx context.Context, req *composev1.DeleteFileReq) (res *composev1.DeleteFileRes, err error) {
	err = c.logic.DeleteFile(ctx, compose.DeleteFileReq{
		FilePath: req.FilePath,
	})
	return
}

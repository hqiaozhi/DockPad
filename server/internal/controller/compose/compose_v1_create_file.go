package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
	"DockPad/internal/service/compose"
)

func (c *ControllerV1) CreateFile(ctx context.Context, req *composev1.CreateFileReq) (res *composev1.CreateFileRes, err error) {
	err = c.logic.CreateFile(ctx, compose.CreateFileReq{
		DirPath:  req.DirPath,
		FileName: req.FileName,
		Content:  req.Content,
		IsDir:    req.IsDir,
	})
	return
}

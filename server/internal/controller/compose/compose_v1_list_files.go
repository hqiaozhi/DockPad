package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
)

func (c *ControllerV1) ListFiles(ctx context.Context, req *composev1.ListFilesReq) (res *composev1.ListFilesRes, err error) {
	result, err := c.logic.ListFiles(ctx, req.DirPath)
	if err != nil {
		return nil, err
	}

	var files []composev1.FileInfo
	for _, f := range result {
		files = append(files, composev1.FileInfo{
			Name:    f.Name,
			Path:    f.Path,
			IsDir:   f.IsDir,
			Size:    f.Size,
			ModTime: f.ModTime,
		})
	}

	return &composev1.ListFilesRes{Files: files}, nil
}

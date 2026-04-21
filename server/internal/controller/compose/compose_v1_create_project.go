package compose

import (
	"context"

	composev1 "DockPad/api/compose/v1"
	"DockPad/internal/service/compose"
)

func (c *ControllerV1) CreateProject(ctx context.Context, req *composev1.CreateProjectReq) (res *composev1.CreateProjectRes, err error) {
	result, err := c.logic.CreateProject(ctx, compose.CreateProjectReq{
		Name:    req.Name,
		DirPath: req.DirPath,
		Content: req.Content,
		Start:   req.Start,
	})
	if err != nil {
		return nil, err
	}

	return &composev1.CreateProjectRes{
		Name:     result.Name,
		YamlPath: result.YamlPath,
		Started:  result.Started,
	}, nil
}

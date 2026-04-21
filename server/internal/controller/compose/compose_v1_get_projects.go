package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

func (c *ControllerV1) GetProjects(ctx context.Context, req *v1.GetProjectsReq) (res *v1.GetProjectsRes, err error) {
	result, err := c.logic.GetProjects(ctx)
	if err != nil {
		return nil, err
	}

	var projects []v1.ProjectInfo
	for _, p := range result.Projects {
		projects = append(projects, v1.ProjectInfo{
			Name:         p.Name,
			WorkDir:      p.WorkDir,
			YamlPath:     p.YamlPath,
			Status:       p.Status,
			ServiceCount: p.ServiceCount,
		})
	}

	return &v1.GetProjectsRes{Projects: projects}, nil
}

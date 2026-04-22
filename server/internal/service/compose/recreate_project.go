package compose

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/docker/compose/v5/pkg/api"
)

func (c *ComposeService) RecreateProject(ctx context.Context, yamlPath string) error {
	state, err := c.getProjectState(ctx, "", yamlPath)
	if err != nil {
		return err
	}
	if state == ProjectStateRunning {
		return errors.New("project is already running, please stop it first")
	}

	fullPath := yamlPath
	if !filepath.IsAbs(fullPath) {
		fullPath = filepath.Join(c.DefaultDir, yamlPath)
	}

	project, err := c.ComposeClient.LoadProject(ctx, api.ProjectLoadOptions{
		ConfigPaths: []string{fullPath},
	})
	if err != nil {
		return err
	}

	return c.ComposeClient.Up(ctx, project, api.UpOptions{
		Create: api.CreateOptions{
			Recreate: api.RecreateDiverged,
			Inherit:  true,
		},
		Start: api.StartOptions{
			Project: project,
		},
	})
}
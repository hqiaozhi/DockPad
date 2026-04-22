package compose

import (
	"context"
	"path/filepath"

	"github.com/docker/compose/v5/pkg/api"
)

func (c *ComposeService) RestartProject(ctx context.Context, name string, yamlPath string) error {
	state, err := c.getProjectState(ctx, name, yamlPath)
	if err != nil {
		return err
	}
	if state != ProjectStateRunning {
		return ErrProjectNotRunning
	}

	if yamlPath != "" {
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
		return c.ComposeClient.Restart(ctx, project.Name, api.RestartOptions{})
	}

	return c.ComposeClient.Restart(ctx, name, api.RestartOptions{})
}
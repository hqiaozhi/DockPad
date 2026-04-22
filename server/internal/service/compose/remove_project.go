package compose

import (
	"context"
	"os"
	"path/filepath"

	"github.com/docker/compose/v5/pkg/api"
)

func (c *ComposeService) RemoveProject(ctx context.Context, name string, yamlPath string) error {
	state, err := c.getProjectState(ctx, name, yamlPath)
	if err != nil {
		return err
	}
	if state == ProjectStateNone {
		return ErrProjectNotExists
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
		if state == ProjectStateRunning {
			if err := c.ComposeClient.Down(ctx, project.Name, api.DownOptions{}); err != nil {
				return err
			}
		}
		projectDir := filepath.Dir(fullPath)
		return os.RemoveAll(projectDir)
	}

	if state == ProjectStateRunning {
		if err := c.ComposeClient.Down(ctx, name, api.DownOptions{}); err != nil {
			return err
		}
	}
	projectDir := filepath.Join(c.DefaultDir, name)
	return os.RemoveAll(projectDir)
}
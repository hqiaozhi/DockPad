package compose

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/docker/compose/v5/pkg/api"
)

func (c *ComposeService) UpProject(ctx context.Context, yamlPath string) error {
	state, err := c.getProjectState(ctx, "", yamlPath)
	if err != nil {
		return err
	}
	if state == ProjectStateRunning {
		return errors.New("project is already running")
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

func (c *ComposeService) StartProject(ctx context.Context, name string, yamlPath string) error {
	state, err := c.getProjectState(ctx, name, yamlPath)
	if err != nil {
		return err
	}
	if state == ProjectStateNone {
		return ErrProjectNotCreated
	}
	if state != ProjectStateStopped {
		return ErrProjectNotStopped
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
		return c.ComposeClient.Start(ctx, project.Name, api.StartOptions{Project: project})
	}

	return c.ComposeClient.Start(ctx, name, api.StartOptions{})
}

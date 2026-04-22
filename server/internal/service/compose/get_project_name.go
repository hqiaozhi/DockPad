package compose

import (
	"context"
	"path/filepath"

	"github.com/docker/compose/v5/pkg/api"
)

func (c *ComposeService) getProjectName(ctx context.Context, name string, yamlPath string) (string, string, error) {
	if yamlPath != "" {
		fullPath := yamlPath
		if !filepath.IsAbs(fullPath) {
			fullPath = filepath.Join(c.DefaultDir, yamlPath)
		}
		project, err := c.ComposeClient.LoadProject(ctx, api.ProjectLoadOptions{
			ConfigPaths: []string{fullPath},
		})
		if err != nil {
			return "", "", err
		}
		return project.Name, fullPath, nil
	}
	return name, "", nil
}
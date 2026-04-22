package compose

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/docker/compose/v5/pkg/api"
)

func (c *ComposeService) GetProjects(ctx context.Context) ([]ProjectInfo, error) {
	runningProjects, err := c.ComposeClient.List(ctx, api.ListOptions{})
	if err != nil {
		return nil, err
	}

	runningMap := make(map[string]string)
	for _, p := range runningProjects {
		runningMap[p.Name] = p.Status
	}

	var result []ProjectInfo

	err = filepath.Walk(c.DefaultDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if info.IsDir() {
			return nil
		}

		if !strings.HasSuffix(strings.ToLower(info.Name()), ".yml") && !strings.HasSuffix(strings.ToLower(info.Name()), ".yaml") {
			return nil
		}

		relPath, err := filepath.Rel(c.DefaultDir, path)
		if err != nil {
			return nil
		}

		projectName, serviceCount, err := c.getProjectNameAndServicesFromYaml(path)
		if err != nil {
			return nil
		}

		status := "stopped"
		if s, ok := runningMap[projectName]; ok {
			status = s
		}

		workDir := filepath.Dir(relPath)
		if workDir == "." {
			workDir = ""
		}

		result = append(result, ProjectInfo{
			Name:         projectName,
			WorkDir:      workDir,
			YamlPath:     relPath,
			Status:       status,
			ServiceCount: serviceCount,
		})

		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}
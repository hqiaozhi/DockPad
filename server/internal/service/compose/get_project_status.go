package compose

import (
	"context"

	"github.com/docker/compose/v5/pkg/api"
)

func (c *ComposeService) GetProjectStatus(ctx context.Context, name string, yamlPath string) (*ServiceStatus, error) {
	projectName, _, err := c.getProjectName(ctx, name, yamlPath)
	if err != nil {
		return nil, err
	}

	containers, err := c.ComposeClient.Ps(ctx, projectName, api.PsOptions{})
	if err != nil {
		return nil, err
	}

	if len(containers) == 0 {
		return &ServiceStatus{Name: projectName, Status: "stopped"}, nil
	}

	state := containers[0].State
	return &ServiceStatus{
		Name:       containers[0].Labels["com.docker.compose.service"],
		Image:      containers[0].Image,
		Status:     string(state),
		Containers: len(containers),
	}, nil
}

func (c *ComposeService) InspectProject(ctx context.Context, name string, yamlPath string) (*ProjectInfo, error) {
	projectName, _, err := c.getProjectName(ctx, name, yamlPath)
	if err != nil {
		return nil, err
	}

	workDir := name
	filePath := name
	if yamlPath != "" {
		workDir = projectName
		filePath = yamlPath
	}

	return &ProjectInfo{
		Name:     projectName,
		WorkDir:  workDir,
		YamlPath: filePath,
	}, nil
}

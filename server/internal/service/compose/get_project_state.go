package compose

import (
	"context"

	"github.com/docker/compose/v5/pkg/api"
)

func (c *ComposeService) getProjectState(ctx context.Context, name string, yamlPath string) (ProjectState, error) {
	projectName, _, err := c.getProjectName(ctx, name, yamlPath)
	if err != nil {
		return ProjectStateNone, err
	}

	containers, err := c.ComposeClient.Ps(ctx, projectName, api.PsOptions{})
	if err != nil {
		if err.Error() == "no containers found" || containsNoResources(err.Error()) {
			return ProjectStateStopped, nil
		}
		return ProjectStateNone, err
	}

	if len(containers) == 0 {
		return ProjectStateStopped, nil
	}

	for _, container := range containers {
		if container.State == "running" {
			return ProjectStateRunning, nil
		}
	}

	return ProjectStateStopped, nil
}
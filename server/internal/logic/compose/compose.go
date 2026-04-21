package compose

import (
	"context"
)

type ComposeResponse struct {
	List []string
}

func (c *Compose) GetComposeProjects(ctx context.Context) (res *ComposeResponse, err error) {
	projects, err := c.SVC.DockerService.ListCompose(ctx)
	if err != nil {
		return nil, err
	}

	return &ComposeResponse{List: projects}, nil
}

func (c *Compose) CreateCompose(ctx context.Context, dirPath string, config map[string]interface{}) (projectName string, err error) {
	return c.SVC.DockerService.CreateCompose(ctx, dirPath, config)
}

func (c *Compose) UpCompose(ctx context.Context, yamlPath string) error {
	return c.SVC.DockerService.UpCompose(ctx, yamlPath)
}

func (c *Compose) DownCompose(ctx context.Context, projectName string) error {
	return c.SVC.DockerService.DownCompose(ctx, projectName)
}

func (c *Compose) StartCompose(ctx context.Context, projectName string) error {
	return c.SVC.DockerService.StartCompose(ctx, projectName)
}

func (c *Compose) StopCompose(ctx context.Context, projectName string) error {
	return c.SVC.DockerService.StopCompose(ctx, projectName)
}

func (c *Compose) RestartCompose(ctx context.Context, projectName string) error {
	return c.SVC.DockerService.RestartCompose(ctx, projectName)
}

func (c *Compose) RemoveCompose(ctx context.Context, projectName string) error {
	return c.SVC.DockerService.RemoveCompose(ctx, projectName)
}

func (c *Compose) LogsCompose(ctx context.Context, projectName string) (logs string, err error) {
	return c.SVC.DockerService.LogsCompose(ctx, projectName)
}
package docker

import (
	"context"
)

type ComposeResponse struct {
	List []string
}

func (d *Docker) GetComposeProjects(ctx context.Context) (res *ComposeResponse, err error) {
	projects, err := d.SVC.DockerService.ListCompose(ctx)
	if err != nil {
		return nil, err
	}

	return &ComposeResponse{List: projects}, nil
}

func (d *Docker) CreateCompose(ctx context.Context, dirPath string, config map[string]interface{}) (projectName string, err error) {
	return d.SVC.DockerService.CreateCompose(ctx, dirPath, config)
}

func (d *Docker) UpCompose(ctx context.Context, yamlPath string) error {
	return d.SVC.DockerService.UpCompose(ctx, yamlPath)
}

func (d *Docker) DownCompose(ctx context.Context, projectName string) error {
	return d.SVC.DockerService.DownCompose(ctx, projectName)
}

func (d *Docker) StartCompose(ctx context.Context, projectName string) error {
	return d.SVC.DockerService.StartCompose(ctx, projectName)
}

func (d *Docker) StopCompose(ctx context.Context, projectName string) error {
	return d.SVC.DockerService.StopCompose(ctx, projectName)
}

func (d *Docker) RestartCompose(ctx context.Context, projectName string) error {
	return d.SVC.DockerService.RestartCompose(ctx, projectName)
}

func (d *Docker) RemoveCompose(ctx context.Context, projectName string) error {
	return d.SVC.DockerService.RemoveCompose(ctx, projectName)
}

func (d *Docker) LogsCompose(ctx context.Context, projectName string) (logs string, err error) {
	return d.SVC.DockerService.LogsCompose(ctx, projectName)
}

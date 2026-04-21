package compose

import (
	"context"
	"os"
	"path/filepath"
	"strconv"

	"github.com/compose-spec/compose-go/v2/cli"
	"github.com/docker/compose/v5/pkg/api"
)

func (c *ComposeService) GetProjects(ctx context.Context) ([]ProjectInfo, error) {
	projects, err := c.ComposeClient.List(ctx, api.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []ProjectInfo
	for _, project := range projects {
		result = append(result, ProjectInfo{
			Name:     project.Name,
			WorkDir:  project.Name,
			YamlPath: project.Name,
			Status:   project.Status,
		})
	}

	return result, nil
}

func (c *ComposeService) CreateProject(ctx context.Context, req CreateProjectReq) (*CreateProjectRes, error) {
	projectName := req.Name
	if projectName == "" {
		projectName = "default"
	}

	dirPath := req.DirPath
	if dirPath == "" {
		dirPath = "."
	}

	yamlPath := filepath.Join(dirPath, "docker-compose.yml")

	content := req.Content
	if content == "" {
		content = `name: ` + projectName + `
services:
  app:
    image: nginx:latest
`
	}

	err := os.MkdirAll(dirPath, 0755)
	if err != nil {
		return nil, err
	}

	err = os.WriteFile(yamlPath, []byte(content), 0644)
	if err != nil {
		return nil, err
	}

	res := &CreateProjectRes{
		Name:     projectName,
		YamlPath: yamlPath,
		Started:  false,
	}

	if req.Start {
		err = c.UpProject(ctx, yamlPath)
		if err != nil {
			return res, nil
		}
		res.Started = true
	}

	return res, nil
}

func (c *ComposeService) UpProject(ctx context.Context, yamlPath string) error {
	options, err := cli.NewProjectOptions(
		[]string{yamlPath},
		cli.WithOsEnv,
		cli.WithDotEnv,
	)
	if err != nil {
		return err
	}

	project, err := options.LoadProject(ctx)
	if err != nil {
		return err
	}

	return c.ComposeClient.Up(ctx, project, api.UpOptions{})
}

func (c *ComposeService) DownProject(ctx context.Context, name string, yamlPath string) error {
	downOptions := api.DownOptions{}

	if yamlPath != "" {
		options, err := cli.NewProjectOptions(
			[]string{yamlPath},
			cli.WithOsEnv,
			cli.WithDotEnv,
		)
		if err != nil {
			return err
		}

		project, err := options.LoadProject(ctx)
		if err != nil {
			return err
		}
		return c.ComposeClient.Down(ctx, project.Name, downOptions)
	}

	return c.ComposeClient.Down(ctx, name, downOptions)
}

func (c *ComposeService) RestartProject(ctx context.Context, name string, yamlPath string) error {
	if yamlPath != "" {
		options, err := cli.NewProjectOptions(
			[]string{yamlPath},
			cli.WithOsEnv,
			cli.WithDotEnv,
		)
		if err != nil {
			return err
		}

		project, err := options.LoadProject(ctx)
		if err != nil {
			return err
		}
		return c.ComposeClient.Restart(ctx, project.Name, api.RestartOptions{})
	}

	return c.ComposeClient.Restart(ctx, name, api.RestartOptions{})
}

func (c *ComposeService) RemoveProject(ctx context.Context, name string, yamlPath string) error {
	removeOptions := api.RemoveOptions{
		Force: true,
	}

	if yamlPath != "" {
		options, err := cli.NewProjectOptions(
			[]string{yamlPath},
			cli.WithOsEnv,
			cli.WithDotEnv,
		)
		if err != nil {
			return err
		}

		project, err := options.LoadProject(ctx)
		if err != nil {
			return err
		}
		return c.ComposeClient.Remove(ctx, project.Name, removeOptions)
	}

	return c.ComposeClient.Remove(ctx, name, removeOptions)
}

func (c *ComposeService) GetProjectStatus(ctx context.Context, name string, yamlPath string) (*ServiceStatus, error) {
	projectName := name
	if yamlPath != "" {
		options, err := cli.NewProjectOptions(
			[]string{yamlPath},
			cli.WithOsEnv,
			cli.WithDotEnv,
		)
		if err != nil {
			return nil, err
		}

		project, err := options.LoadProject(ctx)
		if err != nil {
			return nil, err
		}
		projectName = project.Name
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

func (c *ComposeService) GetProjectLogs(ctx context.Context, name string, tail int, since string) (string, error) {
	var logContent string
	consumer := &logConsumer{content: &logContent}

	logOptions := api.LogOptions{}
	if tail > 0 {
		logOptions.Tail = strconv.Itoa(tail)
	}
	if since != "" {
		logOptions.Since = since
	}

	err := c.ComposeClient.Logs(ctx, name, consumer, logOptions)
	if err != nil {
		return "", err
	}

	return logContent, nil
}

func (c *ComposeService) InspectProject(ctx context.Context, name string, yamlPath string) (*ProjectInfo, error) {
	projectName := name
	workDir := name
	filePath := name

	if yamlPath != "" {
		options, err := cli.NewProjectOptions(
			[]string{yamlPath},
			cli.WithOsEnv,
			cli.WithDotEnv,
		)
		if err != nil {
			return nil, err
		}

		project, err := options.LoadProject(ctx)
		if err != nil {
			return nil, err
		}
		projectName = project.Name
		workDir = project.WorkingDir
		filePath = yamlPath
	}

	return &ProjectInfo{
		Name:     projectName,
		WorkDir:  workDir,
		YamlPath: filePath,
	}, nil
}

func (c *ComposeService) ValidateYaml(ctx context.Context, yamlPath string) (*ValidateYamlRes, error) {
	_, err := os.ReadFile(yamlPath)
	if err != nil {
		return &ValidateYamlRes{
			Valid:  false,
			Errors: []string{err.Error()},
		}, err
	}

	options, err := cli.NewProjectOptions(
		[]string{yamlPath},
		cli.WithOsEnv,
		cli.WithDotEnv,
	)
	if err != nil {
		return &ValidateYamlRes{
			Valid:  false,
			Errors: []string{err.Error()},
		}, nil
	}

	_, err = options.LoadProject(ctx)
	if err != nil {
		return &ValidateYamlRes{
			Valid:  false,
			Errors: []string{err.Error()},
		}, nil
	}

	return &ValidateYamlRes{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}, nil
}

type logConsumer struct {
	content *string
}

func (lc *logConsumer) Log(containerName, message string) {
	*lc.content += message
}

func (lc *logConsumer) Err(containerName, message string) {
	*lc.content += message
}

func (lc *logConsumer) Status(container, msg string) {
}

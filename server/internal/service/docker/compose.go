package docker

import (
	"context"
	"encoding/json"
	"os"

	"github.com/compose-spec/compose-go/v2/cli"
	"github.com/docker/compose/v5/pkg/api"
)

// CreateCompose 创建一个 Compose 项目
func (d *DockerService) CreateCompose(ctx context.Context, dirPath string, config map[string]interface{}) (string, error) {
	// 从配置中获取项目名称
	projectName, ok := config["name"].(string)
	if !ok {
		projectName = "default"
	}

	// 构建 docker-compose.yml 文件路径
	filePath := dirPath + "/docker-compose.yml"

	// 将配置写入 docker-compose.yml 文件
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return "", err
	}

	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		return "", err
	}

	return projectName, nil
}

// ListComposeProjects 列出所有 Compose 项目
func (c *DockerService) ListCompose(ctx context.Context) ([]string, error) {
	projects, err := c.ComposeClient.List(ctx, api.ListOptions{})
	if err != nil {
		return nil, err
	}

	var projectNames []string
	for _, project := range projects {
		projectNames = append(projectNames, project.Name)
	}

	return projectNames, nil
}

// UpCompose 启动 Compose 项目
func (c *DockerService) UpCompose(ctx context.Context, yamlPath string) error {
	// 从 yaml 文件加载 Compose 项目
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

	// 使用 Compose API 启动项目
	return c.ComposeClient.Up(ctx, project, api.UpOptions{})
}

// DownCompose 停止并删除 Compose 项目
func (c *DockerService) DownCompose(ctx context.Context, projectName string) error {
	return c.ComposeClient.Down(ctx, projectName, api.DownOptions{})
}

// StartCompose 启动已存在的 Compose 项目
func (c *DockerService) StartCompose(ctx context.Context, projectName string) error {
	return c.ComposeClient.Start(ctx, projectName, api.StartOptions{})
}

// StopCompose 停止 Compose 项目
func (c *DockerService) StopCompose(ctx context.Context, projectName string) error {
	return c.ComposeClient.Stop(ctx, projectName, api.StopOptions{})
}

// RestartCompose 重启 Compose 项目
func (c *DockerService) RestartCompose(ctx context.Context, projectName string) error {
	return c.ComposeClient.Restart(ctx, projectName, api.RestartOptions{})
}

// RemoveCompose 删除 Compose 项目
func (c *DockerService) RemoveCompose(ctx context.Context, projectName string) error {
	return c.ComposeClient.Remove(ctx, projectName, api.RemoveOptions{})
}

// LogsCompose 获取 Compose 项目的日志
func (c *DockerService) LogsCompose(ctx context.Context, projectName string) (string, error) {
	var logContent string
	consumer := &logConsumer{content: &logContent}

	err := c.ComposeClient.Logs(ctx, projectName, consumer, api.LogOptions{})
	if err != nil {
		return "", err
	}

	return logContent, nil
}

// logConsumer 实现 api.LogConsumer 接口来收集日志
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
	// 忽略状态消息
}

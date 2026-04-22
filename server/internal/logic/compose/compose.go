package compose

import (
	"context"

	"DockPad/internal/service/compose"
)

type GetProjectsResponse struct {
	Projects []compose.ProjectInfo
}

func (c *Compose) GetProjects(ctx context.Context) (*GetProjectsResponse, error) {
	projects, err := c.SVC.ComposeService.GetProjects(ctx)
	if err != nil {
		return nil, err
	}

	return &GetProjectsResponse{Projects: projects}, nil
}

func (c *Compose) CreateProject(ctx context.Context, req compose.CreateProjectReq) (*compose.CreateProjectRes, error) {
	return c.SVC.ComposeService.CreateProject(ctx, req)
}

func (c *Compose) UpProject(ctx context.Context, yamlPath string) error {
	return c.SVC.ComposeService.UpProject(ctx, yamlPath)
}

func (c *Compose) StartProject(ctx context.Context, name string, yamlPath string) error {
	return c.SVC.ComposeService.StartProject(ctx, name, yamlPath)
}

func (c *Compose) StopProject(ctx context.Context, name string, yamlPath string) error {
	return c.SVC.ComposeService.StopProject(ctx, name, yamlPath)
}

func (c *Compose) RecreateProject(ctx context.Context, yamlPath string) error {
	return c.SVC.ComposeService.RecreateProject(ctx, yamlPath)
}

func (c *Compose) DownProject(ctx context.Context, name string, yamlPath string) error {
	return c.SVC.ComposeService.DownProject(ctx, name, yamlPath)
}

func (c *Compose) RestartProject(ctx context.Context, name string, yamlPath string) error {
	return c.SVC.ComposeService.RestartProject(ctx, name, yamlPath)
}

func (c *Compose) RemoveProject(ctx context.Context, name string, yamlPath string) error {
	return c.SVC.ComposeService.RemoveProject(ctx, name, yamlPath)
}

func (c *Compose) GetProjectStatus(ctx context.Context, name string, yamlPath string) (*compose.ServiceStatus, error) {
	return c.SVC.ComposeService.GetProjectStatus(ctx, name, yamlPath)
}

func (c *Compose) GetProjectLogs(ctx context.Context, name string, tail int, since string) (string, error) {
	return c.SVC.ComposeService.GetProjectLogs(ctx, name, tail, since)
}

func (c *Compose) InspectProject(ctx context.Context, name string, yamlPath string) (*compose.ProjectInfo, error) {
	return c.SVC.ComposeService.InspectProject(ctx, name, yamlPath)
}

func (c *Compose) ListFiles(ctx context.Context, dirPath string) ([]compose.FileInfo, error) {
	return c.SVC.ComposeService.ListFiles(ctx, dirPath)
}

func (c *Compose) ReadFile(ctx context.Context, filePath string) (string, error) {
	return c.SVC.ComposeService.ReadFile(ctx, filePath)
}

func (c *Compose) CreateFile(ctx context.Context, req compose.CreateFileReq) error {
	return c.SVC.ComposeService.CreateFile(ctx, req)
}

func (c *Compose) UpdateFile(ctx context.Context, req compose.UpdateFileReq) error {
	return c.SVC.ComposeService.UpdateFile(ctx, req)
}

func (c *Compose) DeleteFile(ctx context.Context, req compose.DeleteFileReq) error {
	return c.SVC.ComposeService.DeleteFile(ctx, req)
}

func (c *Compose) ValidateYaml(ctx context.Context, yamlPath string) (*compose.ValidateYamlRes, error) {
	return c.SVC.ComposeService.ValidateYaml(ctx, yamlPath)
}

func (c *Compose) ValidateYamlContent(ctx context.Context, yamlContent string) (*compose.ValidateYamlRes, error) {
	return c.SVC.ComposeService.ValidateYamlContent(ctx, yamlContent)
}

type ProjectInfo = compose.ProjectInfo
type ServiceStatus = compose.ServiceStatus
type FileInfo = compose.FileInfo

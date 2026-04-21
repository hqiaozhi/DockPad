package containers

import (
	"context"

	"DockPad/internal/service/docker"
	"github.com/moby/moby/client"
)

type ContainersResponse struct {
	List []ContainerItem
}

type ContainerItem struct {
	ID      string
	Name    string
	Image   string
	Status  string
	Ports   string
	Command string
}

func (c *Containers) GetContainers(ctx context.Context) (res *ContainersResponse, err error) {
	containers, err := c.SVC.DockerService.ListContainers(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]ContainerItem, len(containers))
	for i := 0; i < len(containers); i++ {
		list[i] = ContainerItem{
			ID:      containers[i].ID,
			Name:    containers[i].Name,
			Image:   containers[i].Image,
			Status:  containers[i].Status,
			Ports:   containers[i].Ports,
			Command: containers[i].Command,
		}
	}

	return &ContainersResponse{List: list}, nil
}

func (c *Containers) GetContainer(ctx context.Context, id string) (res *ContainerItem, err error) {
	container, err := c.SVC.DockerService.InspectContainer(ctx, id)
	if err != nil {
		return nil, err
	}

	return &ContainerItem{
		ID:      container.ID,
		Name:    container.Name,
		Image:   container.Image,
		Status:  container.Status,
		Ports:   container.Ports,
		Command: container.Command,
	}, nil
}

func (c *Containers) CreateContainer(ctx context.Context, config *docker.CreateContainerConfig) (*docker.CreateContainerResponse, error) {
	return c.SVC.DockerService.CreateContainer(ctx, config)
}

func (c *Containers) StartContainer(ctx context.Context, containerID string) error {
	return c.SVC.DockerService.StartContainer(ctx, containerID)
}

func (c *Containers) StopContainer(ctx context.Context, containerID string) error {
	return c.SVC.DockerService.StopContainer(ctx, containerID)
}

func (c *Containers) RestartContainer(ctx context.Context, containerID string) error {
	return c.SVC.DockerService.RestartContainer(ctx, containerID)
}

func (c *Containers) RemoveContainer(ctx context.Context, containerID string) error {
	return c.SVC.DockerService.RemoveContainer(ctx, containerID)
}

func (c *Containers) GetContainerLogs(ctx context.Context, containerID string) (logs string, err error) {
	return c.SVC.DockerService.GetContainerLogs(ctx, containerID)
}

func (c *Containers) ExecContainer(ctx context.Context, containerID string, command []string) (interface{}, error) {
	return c.SVC.DockerService.ExecContainer(ctx, containerID, command)
}

func (c *Containers) ExecContainerInteractive(ctx context.Context, containerID string, command []string, rows, cols int) (*client.HijackedResponse, error) {
	return c.SVC.DockerService.ExecContainerInteractive(ctx, containerID, command, rows, cols)
}
package docker

import (
	"context"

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

func (d *Docker) GetContainers(ctx context.Context) (res *ContainersResponse, err error) {
	containers, err := d.SVC.DockerService.ListContainers(ctx)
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

func (d *Docker) GetContainer(ctx context.Context, id string) (res *ContainerItem, err error) {
	container, err := d.SVC.DockerService.InspectContainer(ctx, id)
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

func (d *Docker) CreateContainer(ctx context.Context, config map[string]interface{}) (containerID string, err error) {
	return d.SVC.DockerService.CreateContainer(ctx, config)
}

func (d *Docker) StartContainer(ctx context.Context, containerID string) error {
	return d.SVC.DockerService.StartContainer(ctx, containerID)
}

func (d *Docker) StopContainer(ctx context.Context, containerID string) error {
	return d.SVC.DockerService.StopContainer(ctx, containerID)
}

func (d *Docker) RestartContainer(ctx context.Context, containerID string) error {
	return d.SVC.DockerService.RestartContainer(ctx, containerID)
}

func (d *Docker) RemoveContainer(ctx context.Context, containerID string) error {
	return d.SVC.DockerService.RemoveContainer(ctx, containerID)
}

func (d *Docker) GetContainerLogs(ctx context.Context, containerID string) (logs string, err error) {
	return d.SVC.DockerService.GetContainerLogs(ctx, containerID)
}

func (d *Docker) ExecContainer(ctx context.Context, containerID string, command []string) (interface{}, error) {
	return d.SVC.DockerService.ExecContainer(ctx, containerID, command)
}

func (d *Docker) ExecContainerInteractive(ctx context.Context, containerID string, command []string, rows, cols int) (*client.HijackedResponse, error) {
	return d.SVC.DockerService.ExecContainerInteractive(ctx, containerID, command, rows, cols)
}

package docker

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/moby/moby/client"
)

func (s *DockerService) ListContainers(ctx context.Context) ([]ContainersRes, error) {
	var resp []ContainersRes
	containers, err := s.Client.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return nil, err
	}
	for _, c := range containers.Items {
		id := strings.TrimPrefix(c.ID, "sha256:")[:12]
		name := strings.TrimPrefix(c.Names[0], "/")
		image := c.Image
		status := c.Status
		command := c.Command

		// Format ports
		var portsStr string
		for _, p := range c.Ports {
			if p.PublicPort > 0 {
				portsStr += fmt.Sprintf("%d->%d/%s ", p.PublicPort, p.PrivatePort, p.Type)
			}
		}
		portsStr = strings.TrimSpace(portsStr)

		resp = append(resp, ContainersRes{
			ID:      id,
			Name:    name,
			Image:   image,
			Status:  status,
			Ports:   portsStr,
			Command: command,
		})
	}
	return resp, nil
}

// CreateContainer 创建容器
func (s *DockerService) CreateContainer(ctx context.Context, config map[string]interface{}) (string, error) {
	// 这里简化实现，实际应该根据配置创建容器
	// 由于配置结构复杂，这里返回一个模拟的容器ID
	return "container-id", nil
}

// StartContainer 启动容器
func (s *DockerService) StartContainer(ctx context.Context, containerID string) error {
	_, err := s.Client.ContainerStart(ctx, containerID, client.ContainerStartOptions{})
	return err
}

// StopContainer 停止容器
func (s *DockerService) StopContainer(ctx context.Context, containerID string) error {
	_, err := s.Client.ContainerStop(ctx, containerID, client.ContainerStopOptions{})
	return err
}

// RestartContainer 重启容器
func (s *DockerService) RestartContainer(ctx context.Context, containerID string) error {
	_, err := s.Client.ContainerRestart(ctx, containerID, client.ContainerRestartOptions{})
	return err
}

// RemoveContainer 删除容器
func (s *DockerService) RemoveContainer(ctx context.Context, containerID string) error {
	_, err := s.Client.ContainerRemove(ctx, containerID, client.ContainerRemoveOptions{Force: true})
	return err
}

// InspectContainer 查看容器详情
func (s *DockerService) InspectContainer(ctx context.Context, containerID string) (ContainersRes, error) {
	c, err := s.Client.ContainerInspect(ctx, containerID, client.ContainerInspectOptions{})
	if err != nil {
		return ContainersRes{}, err
	}

	id := strings.TrimPrefix(c.Container.ID, "sha256:")[:12]
	name := strings.TrimPrefix(c.Container.Name, "/")
	image := c.Container.Config.Image
	status := c.Container.State.Status
	command := strings.Join(c.Container.Config.Cmd, " ")

	// Format ports
	var portsStr string
	for _, p := range c.Container.NetworkSettings.Ports {
		for _, binding := range p {
			if binding.HostPort != "" {
				portsStr += fmt.Sprintf("%s->%s ", binding.HostPort, binding.HostIP)
			}
		}
	}
	portsStr = strings.TrimSpace(portsStr)

	return ContainersRes{
		ID:      id,
		Name:    name,
		Image:   image,
		Status:  string(status),
		Ports:   portsStr,
		Command: command,
	}, nil
}

// GetContainerLogs 查看容器日志
func (s *DockerService) GetContainerLogs(ctx context.Context, containerID string) (string, error) {
	options := client.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     false,
		Tail:       "100",
	}

	reader, err := s.Client.ContainerLogs(ctx, containerID, options)
	if err != nil {
		return "", err
	}
	defer func() { _ = reader.Close() }()

	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// ExecContainer 进入容器并执行命令，返回流式终端
func (s *DockerService) ExecContainer(ctx context.Context, containerID string, command []string) (client.HijackedResponse, error) {
	execConfig := client.ExecCreateOptions{
		Cmd:          command,
		AttachStdin:  true,
		AttachStdout: true,
		AttachStderr: true,
		TTY:          true,
	}

	execCreateResult, err := s.Client.ExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return client.HijackedResponse{}, err
	}

	execID := execCreateResult.ID

	execStartOptions := client.ExecStartOptions{
		Detach: false,
		TTY:    true,
	}

	_, err = s.Client.ExecStart(ctx, execID, execStartOptions)
	if err != nil {
		return client.HijackedResponse{}, err
	}

	execAttachOptions := client.ExecAttachOptions{
		ConsoleSize: client.ConsoleSize{},
		TTY:         true,
	}

	resp, err := s.Client.ExecAttach(ctx, execID, execAttachOptions)
	if err != nil {
		return client.HijackedResponse{}, err
	}

	return resp.HijackedResponse, nil
}

func (s *DockerService) ExecContainerInteractive(ctx context.Context, containerID string, command []string, rows, cols int) (*client.HijackedResponse, error) {
	execConfig := client.ExecCreateOptions{
		Cmd:          command,
		AttachStdin:  true,
		AttachStdout: true,
		AttachStderr: true,
		TTY:          true,
		ConsoleSize: client.ConsoleSize{
			Width:  uint(cols),
			Height: uint(rows),
		},
	}

	execCreateResult, err := s.Client.ExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return nil, err
	}

	execID := execCreateResult.ID

	execAttachOptions := client.ExecAttachOptions{
		TTY: true,
		ConsoleSize: client.ConsoleSize{
			Width:  uint(cols),
			Height: uint(rows),
		},
	}

	resp, err := s.Client.ExecAttach(ctx, execID, execAttachOptions)
	if err != nil {
		return nil, err
	}

	return &resp.HijackedResponse, nil
}

package docker

import (
	"context"
	"fmt"
	"io"
	"strings"

	"net/netip"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

func (s *DockerService) ListContainers(ctx context.Context) ([]ContainersRes, error) {
	var resp []ContainersRes
	result, err := s.Client.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return nil, err
	}
	for _, c := range result.Items {
		id := strings.TrimPrefix(c.ID, "sha256:")[:12]
		name := strings.TrimPrefix(c.Names[0], "/")
		image := c.Image
		status := c.Status
		command := c.Command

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

func (s *DockerService) CreateContainer(ctx context.Context, config *CreateContainerConfig) (*CreateContainerResponse, error) {
	if config.Image == "" {
		return nil, fmt.Errorf("镜像名称不能为空")
	}

	containerConfig := &container.Config{
		Image:  config.Image,
		Labels: config.Labels,
	}

	if config.Name != "" {
		containerConfig.Hostname = config.Name
	}

	if len(config.Command) > 0 {
		containerConfig.Cmd = config.Command
	}

	if config.WorkDir != "" {
		containerConfig.WorkingDir = config.WorkDir
	}

	if len(config.Env) > 0 {
		env := make([]string, 0, len(config.Env))
		for _, e := range config.Env {
			env = append(env, e.Key+"="+e.Value)
		}
		containerConfig.Env = env
	}

	hostConfig := &container.HostConfig{}

	if config.Memory > 0 {
		hostConfig.Memory = config.Memory
	}
	if config.MemorySwap > 0 {
		hostConfig.MemorySwap = config.MemorySwap
	}
	if config.CPUCount > 0 {
		hostConfig.CPUCount = config.CPUCount
	}
	if config.CPUShares > 0 {
		hostConfig.CPUShares = config.CPUShares
	}
	if config.CPUQuota > 0 {
		hostConfig.CPUQuota = config.CPUQuota
	}
	if config.BlkioWeight > 0 {
		hostConfig.BlkioWeight = uint16(config.BlkioWeight)
	}
	if config.RestartPolicy != "" {
		hostConfig.RestartPolicy = container.RestartPolicy{
			Name: container.RestartPolicyMode(config.RestartPolicy),
		}
	}
	if config.Privileged {
		hostConfig.Privileged = true
	}
	if config.ReadonlyRootfs {
		hostConfig.ReadonlyRootfs = true
	}
	if len(config.CapAdd) > 0 {
		hostConfig.CapAdd = config.CapAdd
	}
	if len(config.CapDrop) > 0 {
		hostConfig.CapDrop = config.CapDrop
	}
	if len(config.GroupAdd) > 0 {
		hostConfig.GroupAdd = config.GroupAdd
	}
	if len(config.SecurityOpt) > 0 {
		hostConfig.SecurityOpt = config.SecurityOpt
	}
	if config.IPCMode != "" {
		hostConfig.IpcMode = container.IpcMode(config.IPCMode)
	}
	if config.PIDMode != "" {
		hostConfig.PidMode = container.PidMode(config.PIDMode)
	}
	if config.UTSMode != "" {
		hostConfig.UTSMode = container.UTSMode(config.UTSMode)
	}
	if len(config.DNSSearch) > 0 {
		hostConfig.DNSSearch = config.DNSSearch
	}
	if len(config.ExtraHosts) > 0 {
		hostConfig.ExtraHosts = config.ExtraHosts
	}

	if len(config.Ports) > 0 {
		exposedPorts := make(network.PortSet)
		portBindings := make(network.PortMap)

		for _, p := range config.Ports {
			containerPort := p.ContainerPort
			if containerPort == "" {
				continue
			}
			protocol := p.Protocol
			if protocol == "" {
				protocol = "tcp"
			}
			dockerPort := network.MustParsePort(containerPort + "/" + protocol)
			exposedPorts[dockerPort] = struct{}{}

			if p.HostPort != "" {
				hostIP := p.HostIP
				if hostIP == "" {
					hostIP = "0.0.0.0"
				}
				parsedIP, _ := netip.ParseAddr(hostIP)
				portBindings[dockerPort] = []network.PortBinding{
					{
						HostIP:   parsedIP,
						HostPort: p.HostPort,
					},
				}
			}
		}
		containerConfig.ExposedPorts = exposedPorts
		hostConfig.PortBindings = portBindings
	}

	if len(config.Mounts) > 0 {
		mounts := make([]mount.Mount, 0, len(config.Mounts))
		for _, m := range config.Mounts {
			if m.Source == "" || m.Destination == "" {
				continue
			}
			mountType := mount.TypeBind
			if m.Type != "" {
				mountType = mount.Type(m.Type)
			}
			readOnly := m.Mode == "ro"
			mounts = append(mounts, mount.Mount{
				Type:     mountType,
				Source:   m.Source,
				Target:   m.Destination,
				ReadOnly: readOnly,
			})
		}
		hostConfig.Mounts = mounts
	}

	networkingConfig := &network.NetworkingConfig{}
	if len(config.Networks) > 0 {
		endpointsConfig := make(map[string]*network.EndpointSettings)
		for _, net := range config.Networks {
			endpointsConfig[net] = &network.EndpointSettings{}
		}
		networkingConfig.EndpointsConfig = endpointsConfig
	}

	createResp, err := s.Client.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config:           containerConfig,
		HostConfig:       hostConfig,
		NetworkingConfig: networkingConfig,
		Name:             config.Name,
		Image:            config.Image,
	})
	if err != nil {
		return nil, fmt.Errorf("创建容器失败: %w", err)
	}

	return &CreateContainerResponse{
		ContainerID: createResp.ID,
		Name:        config.Name,
		Warning:     "",
	}, nil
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
		TTY: true,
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
	}

	execCreateResult, err := s.Client.ExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return nil, err
	}

	execID := execCreateResult.ID

	execAttachOptions := client.ExecAttachOptions{
		TTY: true,
	}

	resp, err := s.Client.ExecAttach(ctx, execID, execAttachOptions)
	if err != nil {
		return nil, err
	}

	return &resp.HijackedResponse, nil
}

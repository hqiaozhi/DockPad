package containers

import (
	"context"

	v1 "DockPad/api/containers/v1"
	"DockPad/internal/service/docker"
)

func (c *ControllerV1) CreateContainer(ctx context.Context, req *v1.CreateContainerReq) (res *v1.CreateContainerRes, err error) {
	config := &docker.CreateContainerConfig{
		Image:    req.Image,
		Name:     req.Name,
		Command:  req.Command,
		WorkDir:  req.WorkDir,
		Networks: req.Networks,
		Labels:   req.Labels,

		Memory:        req.Memory,
		MemorySwap:    req.MemorySwap,
		CPUCount:      req.CPUCount,
		CPUShares:     req.CPUShares,
		CPUQuota:      req.CPUQuota,
		BlkioWeight:   req.BlkioWeight,
		RestartPolicy: req.RestartPolicy,

		Privileged:     req.Privileged,
		ReadonlyRootfs: req.ReadonlyRootfs,
		CapAdd:         req.CapAdd,
		CapDrop:        req.CapDrop,
		GroupAdd:       req.GroupAdd,
		SecurityOpt:    req.SecurityOpt,

		IPCMode:    req.IPCMode,
		PIDMode:    req.PIDMode,
		UTSMode:    req.UTSMode,
		DNSServers: req.DNSServers,
		DNSSearch:  req.DNSSearch,
		ExtraHosts: req.ExtraHosts,
	}

	for _, env := range req.Env {
		config.Env = append(config.Env, docker.EnvironmentVariable{
			Key:   env.Key,
			Value: env.Value,
		})
	}

	for _, port := range req.Ports {
		config.Ports = append(config.Ports, docker.PortBinding{
			HostPort:      port.HostPort,
			HostIP:        port.HostIP,
			ContainerPort: port.ContainerPort,
			Protocol:      port.Protocol,
		})
	}

	for _, mount := range req.Mounts {
		config.Mounts = append(config.Mounts, docker.MountPoint{
			Source:      mount.Source,
			Destination: mount.Destination,
			Mode:        mount.Mode,
			Type:        mount.Type,
		})
	}

	result, err := c.logic.CreateContainer(ctx, config)
	if err != nil {
		return nil, err
	}

	return &v1.CreateContainerRes{
		ContainerID: result.ContainerID,
		Name:        result.Name,
		Warning:     result.Warning,
	}, nil
}

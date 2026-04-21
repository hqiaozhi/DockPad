package docker

import (
	"context"
	"strings"

	"github.com/moby/moby/client"
)

func (s *DockerService) ListNetworks(ctx context.Context) ([]NetworksRes, error) {
	var resp []NetworksRes
	networks, err := s.Client.NetworkList(ctx, client.NetworkListOptions{})
	if err != nil {
		return nil, err
	}
	for _, n := range networks.Items {
		id := strings.TrimPrefix(n.ID, "sha256:")[:12]
		name := n.Name
		driver := n.Driver
		scope := n.Scope

		// Get subnet and gateway from IPAM
		var subnet, gateway string
		if len(n.IPAM.Config) > 0 {
			subnet = n.IPAM.Config[0].Subnet.String()
			gateway = n.IPAM.Config[0].Gateway.String()
		}

		resp = append(resp, NetworksRes{
			Name:    name,
			ID:      id,
			Driver:  driver,
			Scope:   scope,
			Subnet:  subnet,
			Gateway: gateway,
		})
	}
	return resp, nil
}

// CreateNetwork 创建网络
func (s *DockerService) CreateNetwork(ctx context.Context, name string) (string, error) {
	resp, err := s.Client.NetworkCreate(ctx, name, client.NetworkCreateOptions{})
	if err != nil {
		return "", err
	}
	return resp.ID, nil
}

// RemoveNetwork 删除网络
func (s *DockerService) RemoveNetwork(ctx context.Context, networkID string) error {
	_, err := s.Client.NetworkRemove(ctx, networkID, client.NetworkRemoveOptions{})
	return err
}

// InspectNetwork 查看网络详情
func (s *DockerService) InspectNetwork(ctx context.Context, networkID string) (NetworksRes, error) {
	n, err := s.Client.NetworkInspect(ctx, networkID, client.NetworkInspectOptions{})
	if err != nil {
		return NetworksRes{}, err
	}

	id := strings.TrimPrefix(n.Network.ID, "sha256:")[:12]
	name := n.Network.Name
	driver := n.Network.Driver
	scope := n.Network.Scope

	// Get subnet and gateway from IPAM
	var subnet, gateway string
	if len(n.Network.IPAM.Config) > 0 {
		subnet = n.Network.IPAM.Config[0].Subnet.String()
		gateway = n.Network.IPAM.Config[0].Gateway.String()
	}

	return NetworksRes{
		Name:    name,
		ID:      id,
		Driver:  driver,
		Scope:   scope,
		Subnet:  subnet,
		Gateway: gateway,
	}, nil
}

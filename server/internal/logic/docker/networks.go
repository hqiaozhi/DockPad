package docker

import (
	"context"
)

type NetworksResponse struct {
	List []NetworkItem
}

type NetworkItem struct {
	Name    string
	ID      string
	Driver  string
	Scope   string
	Subnet  string
	Gateway string
}

func (d *Docker) GetNetworks(ctx context.Context) (res *NetworksResponse, err error) {
	networks, err := d.SVC.DockerService.ListNetworks(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]NetworkItem, len(networks))
	for i := 0; i < len(networks); i++ {
		list[i] = NetworkItem{
			Name:    networks[i].Name,
			ID:      networks[i].ID,
			Driver:  networks[i].Driver,
			Scope:   networks[i].Scope,
			Subnet:  networks[i].Subnet,
			Gateway: networks[i].Gateway,
		}
	}

	return &NetworksResponse{List: list}, nil
}

func (d *Docker) GetNetwork(ctx context.Context, id string) (res *NetworkItem, err error) {
	network, err := d.SVC.DockerService.InspectNetwork(ctx, id)
	if err != nil {
		return nil, err
	}

	return &NetworkItem{
		Name:    network.Name,
		ID:      network.ID,
		Driver:  network.Driver,
		Scope:   network.Scope,
		Subnet:  network.Subnet,
		Gateway: network.Gateway,
	}, nil
}

func (d *Docker) CreateNetwork(ctx context.Context, name string) (networkID string, err error) {
	return d.SVC.DockerService.CreateNetwork(ctx, name)
}

func (d *Docker) RemoveNetwork(ctx context.Context, networkID string) error {
	return d.SVC.DockerService.RemoveNetwork(ctx, networkID)
}

package networks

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

func (n *Networks) GetNetworks(ctx context.Context) (res *NetworksResponse, err error) {
	networks, err := n.SVC.DockerService.ListNetworks(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]NetworkItem, len(networks))
	for idx := range networks {
		list[idx] = NetworkItem{
			Name:    networks[idx].Name,
			ID:      networks[idx].ID,
			Driver:  networks[idx].Driver,
			Scope:   networks[idx].Scope,
			Subnet:  networks[idx].Subnet,
			Gateway: networks[idx].Gateway,
		}
	}

	return &NetworksResponse{List: list}, nil
}

func (n *Networks) GetNetwork(ctx context.Context, id string) (res *NetworkItem, err error) {
	network, err := n.SVC.DockerService.InspectNetwork(ctx, id)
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

func (n *Networks) CreateNetwork(ctx context.Context, name string) (networkID string, err error) {
	return n.SVC.DockerService.CreateNetwork(ctx, name)
}

func (n *Networks) RemoveNetwork(ctx context.Context, networkID string) error {
	return n.SVC.DockerService.RemoveNetwork(ctx, networkID)
}
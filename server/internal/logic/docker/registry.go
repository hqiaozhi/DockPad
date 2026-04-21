package docker

import (
	"context"

	"DockPad/internal/service/docker"
)

type RegistryResponse struct {
	List []string
}

func (d *Docker) LoginRegistry(ctx context.Context, username, password, serverAddress string) error {
	return d.SVC.DockerService.Login(ctx, username, password, serverAddress)
}

func (d *Docker) LogoutRegistry(ctx context.Context, serverAddress string) error {
	return d.SVC.DockerService.Logout(ctx, serverAddress)
}

func (d *Docker) GetLoggedInRegistries(ctx context.Context) (res *RegistryResponse, err error) {
	registries, err := d.SVC.DockerService.GetLoggedInRegistries()
	if err != nil {
		return nil, err
	}

	return &RegistryResponse{List: registries}, nil
}

type RegistryMirrorItem struct {
	URL      string
	Insecure bool
}

func (d *Docker) GetRegistryMirrors(ctx context.Context) (res []RegistryMirrorItem, err error) {
	mirrors, err := d.SVC.DockerService.GetRegistryMirrors()
	if err != nil {
		return nil, err
	}

	list := make([]RegistryMirrorItem, len(mirrors))
	for i := 0; i < len(mirrors); i++ {
		list[i] = RegistryMirrorItem{
			URL:      mirrors[i].URL,
			Insecure: mirrors[i].Insecure,
		}
	}

	return list, nil
}

type AddRegistryMirrorReq struct {
	Mirrors  []string
	Insecure bool
}

func (d *Docker) AddRegistryMirrors(ctx context.Context, req AddRegistryMirrorReq) error {
	return d.SVC.DockerService.AddRegistryMirrors(docker.AddRegistryMirrorReq{
		Mirrors:  req.Mirrors,
		Insecure: req.Insecure,
	})
}

func (d *Docker) RemoveRegistryMirror(ctx context.Context, mirror string) error {
	return d.SVC.DockerService.RemoveRegistryMirror(mirror)
}

func (d *Docker) SetRegistryMirrors(ctx context.Context, mirrors []RegistryMirrorItem) error {
	serviceMirrors := make([]docker.RegistryMirror, len(mirrors))
	for i := 0; i < len(mirrors); i++ {
		serviceMirrors[i] = docker.RegistryMirror{
			URL:      mirrors[i].URL,
			Insecure: mirrors[i].Insecure,
		}
	}
	return d.SVC.DockerService.SetRegistryMirrors(serviceMirrors)
}

package registry

import (
	"context"

	"DockPad/internal/service/docker"
)

type RegistryResponse struct {
	List []string
}

func (r *Registry) LoginRegistry(ctx context.Context, username, password, serverAddress string) error {
	return r.SVC.DockerService.Login(ctx, username, password, serverAddress)
}

func (r *Registry) LogoutRegistry(ctx context.Context, serverAddress string) error {
	return r.SVC.DockerService.Logout(ctx, serverAddress)
}

func (r *Registry) GetLoggedInRegistries(ctx context.Context) (res *RegistryResponse, err error) {
	registries, err := r.SVC.DockerService.GetLoggedInRegistries()
	if err != nil {
		return nil, err
	}

	return &RegistryResponse{List: registries}, nil
}

type RegistryMirrorItem struct {
	URL      string
	Insecure bool
}

func (r *Registry) GetRegistryMirrors(ctx context.Context) (res []RegistryMirrorItem, err error) {
	mirrors, err := r.SVC.DockerService.GetRegistryMirrors()
	if err != nil {
		return nil, err
	}

	list := make([]RegistryMirrorItem, len(mirrors))
	for idx := range mirrors {
		list[idx] = RegistryMirrorItem{
			URL:      mirrors[idx].URL,
			Insecure: mirrors[idx].Insecure,
		}
	}

	return list, nil
}

type AddRegistryMirrorReq struct {
	Mirrors  []string
	Insecure bool
}

func (r *Registry) AddRegistryMirrors(ctx context.Context, req AddRegistryMirrorReq) error {
	return r.SVC.DockerService.AddRegistryMirrors(docker.AddRegistryMirrorReq{
		Mirrors:  req.Mirrors,
		Insecure: req.Insecure,
	})
}

func (r *Registry) RemoveRegistryMirror(ctx context.Context, mirror string) error {
	return r.SVC.DockerService.RemoveRegistryMirror(mirror)
}

func (r *Registry) SetRegistryMirrors(ctx context.Context, mirrors []RegistryMirrorItem) error {
	serviceMirrors := make([]docker.RegistryMirror, len(mirrors))
	for idx := range mirrors {
		serviceMirrors[idx] = docker.RegistryMirror{
			URL:      mirrors[idx].URL,
			Insecure: mirrors[idx].Insecure,
		}
	}
	return r.SVC.DockerService.SetRegistryMirrors(serviceMirrors)
}
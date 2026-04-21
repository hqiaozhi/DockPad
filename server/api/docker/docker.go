// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

type IDockerV1 interface {
	GetComposeProjects(ctx context.Context, req *v1.GetComposeProjectsReq) (res *v1.GetComposeProjectsRes, err error)
	CreateCompose(ctx context.Context, req *v1.CreateComposeReq) (res *v1.CreateComposeRes, err error)
	UpCompose(ctx context.Context, req *v1.UpComposeReq) (res *v1.UpComposeRes, err error)
	DownCompose(ctx context.Context, req *v1.DownComposeReq) (res *v1.DownComposeRes, err error)
	StartCompose(ctx context.Context, req *v1.StartComposeReq) (res *v1.StartComposeRes, err error)
	StopCompose(ctx context.Context, req *v1.StopComposeReq) (res *v1.StopComposeRes, err error)
	RestartCompose(ctx context.Context, req *v1.RestartComposeReq) (res *v1.RestartComposeRes, err error)
	RemoveCompose(ctx context.Context, req *v1.RemoveComposeReq) (res *v1.RemoveComposeRes, err error)
	LogsCompose(ctx context.Context, req *v1.LogsComposeReq) (res *v1.LogsComposeRes, err error)
	GetContainers(ctx context.Context, req *v1.GetContainersReq) (res *v1.GetContainersRes, err error)
	GetContainer(ctx context.Context, req *v1.GetContainerReq) (res *v1.GetContainerRes, err error)
	CreateContainer(ctx context.Context, req *v1.CreateContainerReq) (res *v1.CreateContainerRes, err error)
	StartContainer(ctx context.Context, req *v1.StartContainerReq) (res *v1.StartContainerRes, err error)
	StopContainer(ctx context.Context, req *v1.StopContainerReq) (res *v1.StopContainerRes, err error)
	RestartContainer(ctx context.Context, req *v1.RestartContainerReq) (res *v1.RestartContainerRes, err error)
	RemoveContainer(ctx context.Context, req *v1.RemoveContainerReq) (res *v1.RemoveContainerRes, err error)
	GetContainerLogs(ctx context.Context, req *v1.GetContainerLogsReq) (res *v1.GetContainerLogsRes, err error)
	ExecContainer(ctx context.Context, req *v1.ExecContainerReq) (res *v1.ExecContainerRes, err error)
	CreateTerminal(ctx context.Context, req *v1.CreateTerminalReq) (res *v1.CreateTerminalRes, err error)
	Terminal(ctx context.Context, req *v1.TerminalReq) (res *v1.TerminalRes, err error)
	DockerService(ctx context.Context, req *v1.DockerServiceReq) (res *v1.DockerServiceRes, err error)
	StopDockerService(ctx context.Context, req *v1.StopDockerServiceReq) (res *v1.StopDockerServiceRes, err error)
	RestartDockerService(ctx context.Context, req *v1.RestartDockerServiceReq) (res *v1.RestartDockerServiceRes, err error)
	GetDockerServiceStatus(ctx context.Context, req *v1.GetDockerServiceStatusReq) (res *v1.GetDockerServiceStatusRes, err error)
	PullImage(ctx context.Context, req *v1.PullImageReq) (res *v1.PullImageRes, err error)
	PushImage(ctx context.Context, req *v1.PushImageReq) (res *v1.PushImageRes, err error)
	TagImage(ctx context.Context, req *v1.TagImageReq) (res *v1.TagImageRes, err error)
	SearchImage(ctx context.Context, req *v1.SearchImageReq) (res *v1.SearchImageRes, err error)
	GetNetworks(ctx context.Context, req *v1.GetNetworksReq) (res *v1.GetNetworksRes, err error)
	GetNetwork(ctx context.Context, req *v1.GetNetworkReq) (res *v1.GetNetworkRes, err error)
	CreateNetwork(ctx context.Context, req *v1.CreateNetworkReq) (res *v1.CreateNetworkRes, err error)
	RemoveNetwork(ctx context.Context, req *v1.RemoveNetworkReq) (res *v1.RemoveNetworkRes, err error)
	LoginRegistry(ctx context.Context, req *v1.LoginRegistryReq) (res *v1.LoginRegistryRes, err error)
	LogoutRegistry(ctx context.Context, req *v1.LogoutRegistryReq) (res *v1.LogoutRegistryRes, err error)
	GetLoggedInRegistries(ctx context.Context, req *v1.GetLoggedInRegistriesReq) (res *v1.GetLoggedInRegistriesRes, err error)
	GetRegistryMirrors(ctx context.Context, req *v1.GetRegistryMirrorsReq) (res *v1.GetRegistryMirrorsRes, err error)
	AddRegistryMirrors(ctx context.Context, req *v1.AddRegistryMirrorsReq) (res *v1.AddRegistryMirrorsRes, err error)
	RemoveRegistryMirror(ctx context.Context, req *v1.RemoveRegistryMirrorReq) (res *v1.RemoveRegistryMirrorRes, err error)
	SetRegistryMirrors(ctx context.Context, req *v1.SetRegistryMirrorsReq) (res *v1.SetRegistryMirrorsRes, err error)
	GetImages(ctx context.Context, req *v1.GetImagesReq) (res *v1.GetImagesRes, err error)
	GetImage(ctx context.Context, req *v1.GetImageReq) (res *v1.GetImageRes, err error)
	RemoveImage(ctx context.Context, req *v1.RemoveImageReq) (res *v1.RemoveImageRes, err error)
	GetSystemInfo(ctx context.Context, req *v1.GetSystemInfoReq) (res *v1.GetSystemInfoRes, err error)
	GetDiskUsage(ctx context.Context, req *v1.GetDiskUsageReq) (res *v1.GetDiskUsageRes, err error)
	GetVersion(ctx context.Context, req *v1.GetVersionReq) (res *v1.GetVersionRes, err error)
	Ping(ctx context.Context, req *v1.PingReq) (res *v1.PingRes, err error)
	GetVolumes(ctx context.Context, req *v1.GetVolumesReq) (res *v1.GetVolumesRes, err error)
	GetVolume(ctx context.Context, req *v1.GetVolumeReq) (res *v1.GetVolumeRes, err error)
	CreateVolume(ctx context.Context, req *v1.CreateVolumeReq) (res *v1.CreateVolumeRes, err error)
	RemoveVolume(ctx context.Context, req *v1.RemoveVolumeReq) (res *v1.RemoveVolumeRes, err error)
}

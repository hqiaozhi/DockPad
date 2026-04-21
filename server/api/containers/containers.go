// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package containers

import (
	"context"

	"DockPad/api/containers/v1"
)

type IContainersV1 interface {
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
}

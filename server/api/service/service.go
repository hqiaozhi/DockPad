// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package service

import (
	"context"

	"DockPad/api/service/v1"
)

type IServiceV1 interface {
	DockerService(ctx context.Context, req *v1.DockerServiceReq) (res *v1.DockerServiceRes, err error)
	StopDockerService(ctx context.Context, req *v1.StopDockerServiceReq) (res *v1.StopDockerServiceRes, err error)
	RestartDockerService(ctx context.Context, req *v1.RestartDockerServiceReq) (res *v1.RestartDockerServiceRes, err error)
	GetDockerServiceStatus(ctx context.Context, req *v1.GetDockerServiceStatusReq) (res *v1.GetDockerServiceStatusRes, err error)
}

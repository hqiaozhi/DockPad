// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

type IComposeV1 interface {
	GetComposeProjects(ctx context.Context, req *v1.GetComposeProjectsReq) (res *v1.GetComposeProjectsRes, err error)
	CreateCompose(ctx context.Context, req *v1.CreateComposeReq) (res *v1.CreateComposeRes, err error)
	UpCompose(ctx context.Context, req *v1.UpComposeReq) (res *v1.UpComposeRes, err error)
	DownCompose(ctx context.Context, req *v1.DownComposeReq) (res *v1.DownComposeRes, err error)
	StartCompose(ctx context.Context, req *v1.StartComposeReq) (res *v1.StartComposeRes, err error)
	StopCompose(ctx context.Context, req *v1.StopComposeReq) (res *v1.StopComposeRes, err error)
	RestartCompose(ctx context.Context, req *v1.RestartComposeReq) (res *v1.RestartComposeRes, err error)
	RemoveCompose(ctx context.Context, req *v1.RemoveComposeReq) (res *v1.RemoveComposeRes, err error)
	LogsCompose(ctx context.Context, req *v1.LogsComposeReq) (res *v1.LogsComposeRes, err error)
}

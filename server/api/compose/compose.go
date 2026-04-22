// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package compose

import (
	"context"

	"DockPad/api/compose/v1"
)

type IComposeV1 interface {
	GetProjects(ctx context.Context, req *v1.GetProjectsReq) (res *v1.GetProjectsRes, err error)
	CreateProject(ctx context.Context, req *v1.CreateProjectReq) (res *v1.CreateProjectRes, err error)
	UpProject(ctx context.Context, req *v1.UpProjectReq) (res *v1.UpProjectRes, err error)
	StartProject(ctx context.Context, req *v1.StartProjectReq) (res *v1.StartProjectRes, err error)
	StopProject(ctx context.Context, req *v1.StopProjectReq) (res *v1.StopProjectRes, err error)
	RecreateProject(ctx context.Context, req *v1.RecreateProjectReq) (res *v1.RecreateProjectRes, err error)
	DownProject(ctx context.Context, req *v1.DownProjectReq) (res *v1.DownProjectRes, err error)
	RestartProject(ctx context.Context, req *v1.RestartProjectReq) (res *v1.RestartProjectRes, err error)
	RemoveProject(ctx context.Context, req *v1.RemoveProjectReq) (res *v1.RemoveProjectRes, err error)
	GetProjectStatus(ctx context.Context, req *v1.GetProjectStatusReq) (res *v1.GetProjectStatusRes, err error)
	GetProjectLogs(ctx context.Context, req *v1.GetProjectLogsReq) (res *v1.GetProjectLogsRes, err error)
	InspectProject(ctx context.Context, req *v1.InspectProjectReq) (res *v1.InspectProjectRes, err error)
	ListFiles(ctx context.Context, req *v1.ListFilesReq) (res *v1.ListFilesRes, err error)
	ReadFile(ctx context.Context, req *v1.ReadFileReq) (res *v1.ReadFileRes, err error)
	CreateFile(ctx context.Context, req *v1.CreateFileReq) (res *v1.CreateFileRes, err error)
	UpdateFile(ctx context.Context, req *v1.UpdateFileReq) (res *v1.UpdateFileRes, err error)
	DeleteFile(ctx context.Context, req *v1.DeleteFileReq) (res *v1.DeleteFileRes, err error)
	ValidateYaml(ctx context.Context, req *v1.ValidateYamlReq) (res *v1.ValidateYamlRes, err error)
	ValidateYamlContent(ctx context.Context, req *v1.ValidateYamlContentReq) (res *v1.ValidateYamlContentRes, err error)
}

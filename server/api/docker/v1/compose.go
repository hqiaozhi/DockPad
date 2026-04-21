package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GetComposeProjectsReq struct {
	g.Meta `path:"docker/compose/" method:"GET" tags:"Docker" summary:"获取Compose项目列表"`
}

type GetComposeProjectsRes struct {
	List []string `json:"list" dc:"项目列表"`
}

type CreateComposeReq struct {
	g.Meta   `path:"docker/compose/" method:"POST" tags:"Docker" summary:"创建Compose项目"`
	Name     string `json:"name" v:"required" dc:"项目名称"`
	DirPath  string `json:"dir_path" dc:"配置文件目录"`
}

type CreateComposeRes struct {
	ProjectName string `json:"project_name" dc:"项目名称"`
}

type UpComposeReq struct {
	g.Meta   `path:"docker/compose/:name/up" method:"POST" tags:"Docker" summary:"启动Compose项目"`
	Name     string `json:"name" dc:"项目名称"`
	YamlPath string `json:"yaml_path" v:"required" dc:"docker-compose.yml文件路径"`
}

type UpComposeRes struct{}

type DownComposeReq struct {
	g.Meta `path:"docker/compose/:name/down" method:"POST" tags:"Docker" summary:"停止并删除Compose项目"`
	Name   string `json:"name" dc:"项目名称"`
}

type DownComposeRes struct{}

type StartComposeReq struct {
	g.Meta `path:"docker/compose/:name/start" method:"POST" tags:"Docker" summary:"启动已存在的Compose项目"`
	Name   string `json:"name" dc:"项目名称"`
}

type StartComposeRes struct{}

type StopComposeReq struct {
	g.Meta `path:"docker/compose/:name/stop" method:"POST" tags:"Docker" summary:"停止Compose项目"`
	Name   string `json:"name" dc:"项目名称"`
}

type StopComposeRes struct{}

type RestartComposeReq struct {
	g.Meta `path:"docker/compose/:name/restart" method:"POST" tags:"Docker" summary:"重启Compose项目"`
	Name   string `json:"name" dc:"项目名称"`
}

type RestartComposeRes struct{}

type RemoveComposeReq struct {
	g.Meta `path:"docker/compose/:name" method:"DELETE" tags:"Docker" summary:"删除Compose项目"`
	Name   string `json:"name" dc:"项目名称"`
}

type RemoveComposeRes struct{}

type LogsComposeReq struct {
	g.Meta `path:"docker/compose/:name/logs" method:"GET" tags:"Docker" summary:"获取Compose项目日志"`
	Name   string `json:"name" dc:"项目名称"`
}

type LogsComposeRes struct {
	Logs string `json:"logs" dc:"日志内容"`
}

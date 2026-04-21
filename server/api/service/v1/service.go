package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type DockerServiceReq struct {
	g.Meta `path:"service/start" method:"POST" tags:"Service" summary:"启动Docker服务"`
}

type DockerServiceRes struct{}

type StopDockerServiceReq struct {
	g.Meta `path:"service/stop" method:"POST" tags:"Service" summary:"停止Docker服务"`
}

type StopDockerServiceRes struct{}

type RestartDockerServiceReq struct {
	g.Meta `path:"service/restart" method:"POST" tags:"Service" summary:"重启Docker服务"`
}

type RestartDockerServiceRes struct{}

type GetDockerServiceStatusReq struct {
	g.Meta `path:"service/status" method:"GET" tags:"Service" summary:"获取Docker服务状态"`
}

type GetDockerServiceStatusRes struct {
	Status string `json:"status" dc:"服务状态"`
}
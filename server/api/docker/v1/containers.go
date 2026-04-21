package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GetContainersReq struct {
	g.Meta `path:"docker/containers/" method:"GET" tags:"Docker" summary:"获取容器列表"`
}

type GetContainersRes struct {
	List []ContainerItem `json:"list" dc:"容器列表"`
}

type ContainerItem struct {
	ID      string `json:"id" dc:"容器ID"`
	Name    string `json:"name" dc:"容器名称"`
	Image   string `json:"image" dc:"镜像"`
	Status  string `json:"status" dc:"状态"`
	Ports   string `json:"ports" dc:"端口映射"`
	Command string `json:"command" dc:"命令"`
}

type GetContainerReq struct {
	g.Meta `path:"docker/containers/:id" method:"GET" tags:"Docker" summary:"获取容器详情"`
	Id     string `json:"id" dc:"容器ID"`
}

type GetContainerRes struct {
	ContainerItem
}

type CreateContainerReq struct {
	g.Meta `path:"docker/containers/" method:"POST" tags:"Docker" summary:"创建容器"`
	Image  string        `json:"image" v:"required" dc:"镜像名称"`
	Name   string        `json:"name" dc:"容器名称"`
	Ports  []PortMapping `json:"ports" dc:"端口映射"`
	Env    []string      `json:"env" dc:"环境变量"`
	Dir    string        `json:"dir" dc:"工作目录"`
}

type PortMapping struct {
	HostPort      int    `json:"host_port" dc:"主机端口"`
	ContainerPort int    `json:"container_port" dc:"容器端口"`
	Protocol      string `json:"protocol" dc:"协议"`
}

type CreateContainerRes struct {
	ContainerID string `json:"container_id" dc:"容器ID"`
}

type StartContainerReq struct {
	g.Meta `path:"docker/containers/:id/start" method:"POST" tags:"Docker" summary:"启动容器"`
	Id     string `json:"id" dc:"容器ID"`
}

type StartContainerRes struct{}

type StopContainerReq struct {
	g.Meta `path:"docker/containers/:id/stop" method:"POST" tags:"Docker" summary:"停止容器"`
	Id     string `json:"id" dc:"容器ID"`
}

type StopContainerRes struct{}

type RestartContainerReq struct {
	g.Meta `path:"docker/containers/:id/restart" method:"POST" tags:"Docker" summary:"重启容器"`
	Id     string `json:"id" dc:"容器ID"`
}

type RestartContainerRes struct{}

type RemoveContainerReq struct {
	g.Meta `path:"docker/containers/:id" method:"DELETE" tags:"Docker" summary:"删除容器"`
	Id     string `json:"id" dc:"容器ID"`
}

type RemoveContainerRes struct{}

type GetContainerLogsReq struct {
	g.Meta `path:"docker/containers/:id/logs" method:"GET" tags:"Docker" summary:"获取容器日志"`
	Id     string `json:"id" dc:"容器ID"`
	Tail   string `json:"tail" dc:"日志行数" df:"100"`
}

type GetContainerLogsRes struct {
	Logs string `json:"logs" dc:"日志内容"`
}

type ExecContainerReq struct {
	g.Meta  `path:"docker/containers/:id/exec" method:"GET" tags:"Docker" summary:"进入容器执行命令"`
	Id      string   `json:"id" dc:"容器ID"`
	Command []string `json:"command" v:"required" dc:"命令"`
}

type ExecContainerRes struct {
	Message string `json:"message" dc:"执行结果"`
}

type CreateTerminalReq struct {
	g.Meta      `path:"docker/terminal/create" method:"POST" tags:"Docker" summary:"创建WebSocket终端会话"`
	ContainerId string `json:"containerId" v:"required" dc:"容器ID"`
}

type CreateTerminalRes struct {
	SessionId string `json:"sessionId" dc:"会话ID"`
}

type TerminalReq struct {
	g.Meta    `path:"docker/terminal" method:"GET" tags:"Docker" summary:"WebSocket交互式终端"`
	SessionId string `json:"sessionId" dc:"会话ID"`
}

type TerminalRes struct {
}

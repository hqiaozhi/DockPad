package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type ContainerItem struct {
	ID      string `json:"id" dc:"容器ID"`
	Name    string `json:"name" dc:"容器名称"`
	Image   string `json:"image" dc:"镜像"`
	Status  string `json:"status" dc:"状态"`
	Ports   string `json:"ports" dc:"端口映射"`
	Command string `json:"command" dc:"命令"`
}

type GetContainersReq struct {
	g.Meta `path:"containers/" method:"GET" tags:"Containers" summary:"获取容器列表"`
}

type GetContainersRes struct {
	List []ContainerItem `json:"list" dc:"容器列表"`
}

type GetContainerReq struct {
	g.Meta `path:"containers/:id" method:"GET" tags:"Containers" summary:"获取容器详情"`
	Id     string `json:"id" dc:"容器ID"`
}

type GetContainerRes struct {
	Data map[string]interface{} `json:"data"`
}

type CreateContainerReq struct {
	g.Meta `path:"containers/" method:"POST" tags:"Containers" summary:"创建容器"`

	Image string `json:"image" v:"required" dc:"镜像名称（必填）"`
	Name  string `json:"name" dc:"容器名称（可选，自动生成）"`

	Command []string `json:"command" dc:"启动命令（可选）"`
	WorkDir string   `json:"work_dir" dc:"工作目录（可选）"`

	Env []struct {
		Key   string `json:"key" dc:"环境变量名"`
		Value string `json:"value" dc:"环境变量值"`
	} `json:"env" dc:"环境变量（可选）"`

	Ports []struct {
		HostPort      string `json:"host_port" dc:"主机端口（可选）"`
		HostIP        string `json:"host_ip" dc:"主机IP（可选，默认0.0.0.0）"`
		ContainerPort string `json:"container_port" v:"required" dc:"容器端口（必填）"`
		Protocol      string `json:"protocol" dc:"协议（可选，默认tcp）"`
	} `json:"ports" dc:"端口映射（可选）"`

	Mounts []struct {
		Source      string `json:"source" v:"required" dc:"源路径或卷名（必填）"`
		Destination string `json:"destination" v:"required" dc:"容器内挂载点（必填）"`
		Mode        string `json:"mode" dc:"模式 ro只读/rw读写（可选，默认rw）"`
		Type        string `json:"type" dc:"挂载类型 bind/volume/tmpfs（可选，默认bind）"`
	} `json:"mounts" dc:"存储挂载（可选）"`

	Networks []string `json:"networks" dc:"加入的网络列表（可选）"`

	Labels map[string]string `json:"labels" dc:"容器标签（可选）"`

	Memory        int64  `json:"memory" dc:"内存限制，字节（可选，0表示不限制）"`
	MemorySwap    int64  `json:"memory_swap" dc:"内存+Swap限制（可选）"`
	CPUCount      int64  `json:"cpu_count" dc:"CPU核心数（可选）"`
	CPUShares     int64  `json:"cpu_shares" dc:"CPU权重（可选）"`
	CPUQuota      int64  `json:"cpu_quota" dc:"CPU配额（可选）"`
	BlkioWeight   int64  `json:"blkio_weight" dc:"IO权重（可选）"`
	RestartPolicy string `json:"restart_policy" dc:"重启策略 no/always/unless-stopped/on-failure（可选，默认no）"`

	Privileged     bool     `json:"privileged" dc:"特权模式（可选，默认false）"`
	ReadonlyRootfs bool     `json:"readonly_rootfs" dc:"只读根文件系统（可选，默认false）"`
	CapAdd         []string `json:"cap_add" dc:"添加Linux capabilities（可选）"`
	CapDrop        []string `json:"cap_drop" dc:"删除Linux capabilities（可选）"`
	GroupAdd       []string `json:"group_add" dc:"补充组（可选）"`
	SecurityOpt    []string `json:"security_opt" dc:"安全选项（可选）"`

	IPCMode    string   `json:"ipc_mode" dc:"IPC模式（可选）"`
	PIDMode    string   `json:"pid_mode" dc:"PID模式（可选）"`
	UTSMode    string   `json:"uts_mode" dc:"UTS模式（可选）"`
	DNSServers []string `json:"dns_servers" dc:"DNS服务器（可选）"`
	DNSSearch  []string `json:"dns_search" dc:"DNS搜索域（可选）"`
	ExtraHosts []string `json:"extra_hosts" dc:"额外hosts映射（可选）"`
}

type CreateContainerRes struct {
	ContainerID string `json:"container_id" dc:"容器ID"`
	Name        string `json:"name" dc:"容器名称"`
	Warning     string `json:"warning" dc:"警告信息"`
}

type StartContainerReq struct {
	g.Meta `path:"containers/:id/start" method:"POST" tags:"Containers" summary:"启动容器"`
	Id     string `json:"id" dc:"容器ID"`
}

type StartContainerRes struct{}

type StopContainerReq struct {
	g.Meta `path:"containers/:id/stop" method:"POST" tags:"Containers" summary:"停止容器"`
	Id     string `json:"id" dc:"容器ID"`
}

type StopContainerRes struct{}

type RestartContainerReq struct {
	g.Meta `path:"containers/:id/restart" method:"POST" tags:"Containers" summary:"重启容器"`
	Id     string `json:"id" dc:"容器ID"`
}

type RestartContainerRes struct{}

type RemoveContainerReq struct {
	g.Meta `path:"containers/:id" method:"DELETE" tags:"Containers" summary:"删除容器"`
	Id     string `json:"id" dc:"容器ID"`
}

type RemoveContainerRes struct{}

type GetContainerLogsReq struct {
	g.Meta `path:"containers/:id/logs" method:"GET" tags:"Containers" summary:"获取容器日志"`
	Id     string `json:"id" dc:"容器ID"`
	Tail   string `json:"tail" dc:"日志行数" df:"100"`
}

type GetContainerLogsRes struct {
	Logs string `json:"logs" dc:"日志内容"`
}

type ExecContainerReq struct {
	g.Meta  `path:"containers/:id/exec" method:"GET" tags:"Containers" summary:"进入容器执行命令"`
	Id      string   `json:"id" dc:"容器ID"`
	Command []string `json:"command" v:"required" dc:"命令"`
}

type ExecContainerRes struct {
	Message string `json:"message" dc:"执行结果"`
}

type CreateTerminalReq struct {
	g.Meta      `path:"terminal/create" method:"POST" tags:"Containers" summary:"创建WebSocket终端会话"`
	ContainerId string `json:"containerId" v:"required" dc:"容器ID"`
}

type CreateTerminalRes struct {
	SessionId string `json:"sessionId" dc:"会话ID"`
}

type TerminalReq struct {
	g.Meta    `path:"terminal" method:"GET" tags:"Containers" summary:"WebSocket交互式终端"`
	SessionId string `json:"sessionId" dc:"会话ID"`
}

type TerminalRes struct{}

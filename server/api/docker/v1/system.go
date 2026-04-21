package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GetSystemInfoReq struct {
	g.Meta `path:"docker/system/info" method:"GET" tags:"Docker" summary:"获取Docker系统信息"`
}

type GetSystemInfoRes struct {
	ServerVersion string `json:"server_version" dc:"Docker版本"`
	KernelVersion string `json:"kernel_version" dc:"内核版本"`
	OS            string `json:"os" dc:"操作系统"`
	Architecture  string `json:"architecture" dc:"架构"`
	CPUs          int    `json:"cpus" dc:"CPU数量"`
	TotalMemory   int64  `json:"total_memory" dc:"总内存"`
	DockerRootDir string `json:"docker_root_dir" dc:"Docker根目录"`
}

type GetDiskUsageReq struct {
	g.Meta `path:"docker/system/disk-usage" method:"GET" tags:"Docker" summary:"获取磁盘使用情况"`
}

type GetDiskUsageRes struct {
	LayersSize int64 `json:"layers_size" dc:"层大小"`
	Containers int   `json:"containers" dc:"容器数量"`
	Images     int   `json:"images" dc:"镜像数量"`
	Volumes    int   `json:"volumes" dc:"卷数量"`
	BuildCache int   `json:"build_cache" dc:"构建缓存数量"`
}

type GetVersionReq struct {
	g.Meta `path:"docker/system/version" method:"GET" tags:"Docker" summary:"获取Docker版本信息"`
}

type GetVersionRes struct {
	Version       string `json:"version" dc:"版本"`
	APIVersion    string `json:"api_version" dc:"API版本"`
	MinAPIVersion string `json:"min_api_version" dc:"最低API版本"`
	Os            string `json:"os" dc:"操作系统"`
	Arch          string `json:"arch" dc:"架构"`
}

type PingReq struct {
	g.Meta `path:"docker/system/ping" method:"GET" tags:"Docker" summary:"测试Docker连接"`
}

type PingRes struct {
	Success bool `json:"success" dc:"是否连接成功"`
}

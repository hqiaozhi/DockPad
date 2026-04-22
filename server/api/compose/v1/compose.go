package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GetProjectsReq struct {
	g.Meta `path:"compose/projects" method:"GET" tags:"Compose" summary:"获取运行中的Compose项目列表"`
}

type GetProjectsRes struct {
	Projects []ProjectInfo `json:"projects" dc:"项目列表"`
}

type ProjectInfo struct {
	Name         string `json:"name" dc:"项目名称"`
	WorkDir      string `json:"work_dir" dc:"工作目录"`
	YamlPath     string `json:"yaml_path" dc:"配置文件路径"`
	Status       string `json:"status" dc:"状态"`
	ServiceCount int    `json:"service_count" dc:"服务数量"`
}

type CreateProjectReq struct {
	g.Meta  `path:"compose/projects" method:"POST" tags:"Compose" summary:"创建Compose项目（创建yaml文件并可选启动）"`
	DirPath string `json:"dir_path" dc:"项目目录路径"`
	Content string `json:"content" v:"required" dc:"yaml文件内容"`
	Start   bool   `json:"start" dc:"是否立即启动"`
}

type CreateProjectRes struct {
	Name     string `json:"name" dc:"项目名称"`
	YamlPath string `json:"yaml_path" dc:"配置文件路径"`
	Started  bool   `json:"started" dc:"是否已启动"`
}

type UpProjectReq struct {
	g.Meta   `path:"compose/projects/:name/up" method:"POST" tags:"Compose" summary:"启动Compose项目"`
	Name     string `json:"name" dc:"项目名称"`
	YamlPath string `json:"yaml_path" v:"required" dc:"docker-compose.yml文件路径"`
}

type UpProjectRes struct{}

type StartProjectReq struct {
	g.Meta   `path:"compose/projects/:name/start" method:"POST" tags:"Compose" summary:"启动已存在的Compose项目"`
	Name     string `json:"name" dc:"项目名称"`
	YamlPath string `json:"yaml_path" v:"required" dc:"docker-compose.yml文件路径"`
}

type StartProjectRes struct{}

type StopProjectReq struct {
	g.Meta   `path:"compose/projects/:name/stop" method:"POST" tags:"Compose" summary:"停止运行中的Compose项目"`
	Name     string `json:"name" dc:"项目名称"`
	YamlPath string `json:"yaml_path" dc:"docker-compose.yml文件路径（可选）"`
}

type StopProjectRes struct{}

type RecreateProjectReq struct {
	g.Meta   `path:"compose/projects/:name/recreate" method:"POST" tags:"Compose" summary:"重建Compose项目"`
	Name     string `json:"name" dc:"项目名称"`
	YamlPath string `json:"yaml_path" v:"required" dc:"docker-compose.yml文件路径"`
}

type RecreateProjectRes struct{}

type DownProjectReq struct {
	g.Meta   `path:"compose/projects/:name/down" method:"POST" tags:"Compose" summary:"停止Compose项目"`
	Name     string `json:"name" dc:"项目名称"`
	YamlPath string `json:"yaml_path" dc:"docker-compose.yml文件路径（可选）"`
}

type DownProjectRes struct{}

type RestartProjectReq struct {
	g.Meta   `path:"compose/projects/:name/restart" method:"POST" tags:"Compose" summary:"重启Compose项目"`
	Name     string `json:"name" dc:"项目名称"`
	YamlPath string `json:"yaml_path" dc:"docker-compose.yml文件路径（可选）"`
}

type RestartProjectRes struct{}

type RemoveProjectReq struct {
	g.Meta   `path:"compose/projects/:name" method:"DELETE" tags:"Compose" summary:"删除Compose项目（停止并删除容器）"`
	Name     string `json:"name" dc:"项目名称"`
	YamlPath string `json:"yaml_path" dc:"docker-compose.yml文件路径（可选）"`
}

type RemoveProjectRes struct{}

type GetProjectStatusReq struct {
	g.Meta   `path:"compose/projects/:name/status" method:"GET" tags:"Compose" summary:"获取项目运行状态"`
	Name     string `json:"name" dc:"项目名称"`
	YamlPath string `json:"yaml_path" dc:"docker-compose.yml文件路径（可选）"`
}

type GetProjectStatusRes struct {
	Name     string          `json:"name" dc:"项目名称"`
	Status   string          `json:"status" dc:"状态"`
	Services []ServiceStatus `json:"services" dc:"服务列表"`
}

type ServiceStatus struct {
	Name       string `json:"name" dc:"服务名称"`
	Image      string `json:"image" dc:"镜像"`
	Status     string `json:"status" dc:"状态"`
	Containers int    `json:"containers" dc:"容器数量"`
}

type GetProjectLogsReq struct {
	g.Meta `path:"compose/projects/:name/logs" method:"GET" tags:"Compose" summary:"获取项目日志"`
	Name   string `json:"name" dc:"项目名称"`
	Tail   int    `json:"tail" dc:"日志行数"`
	Since  string `json:"since" dc:"日志起始时间"`
}

type GetProjectLogsRes struct {
	Logs string `json:"logs" dc:"日志内容"`
}

type InspectProjectReq struct {
	g.Meta   `path:"compose/projects/:name/inspect" method:"GET" tags:"Compose" summary:"查看项目详细信息"`
	Name     string `json:"name" dc:"项目名称"`
	YamlPath string `json:"yaml_path" dc:"docker-compose.yml文件路径（可选）"`
}

type InspectProjectRes struct {
	Name         string                 `json:"name" dc:"项目名称"`
	WorkDir      string                 `json:"work_dir" dc:"工作目录"`
	YamlPath     string                 `json:"yaml_path" dc:"配置文件路径"`
	ServiceCount int                    `json:"service_count" dc:"服务数量"`
	Config       map[string]interface{} `json:"config" dc:"yaml解析后的配置"`
}

type ListFilesReq struct {
	g.Meta  `path:"compose/files" method:"GET" tags:"Compose" summary:"列出目录内容"`
	DirPath string `json:"dir_path" dc:"目录路径"`
}

type FileInfo struct {
	Name    string `json:"name" dc:"文件名称"`
	Path    string `json:"path" dc:"文件路径"`
	IsDir   bool   `json:"is_dir" dc:"是否目录"`
	Size    int64  `json:"size" dc:"文件大小"`
	ModTime int64  `json:"mod_time" dc:"修改时间"`
}

type ListFilesRes struct {
	Files []FileInfo `json:"files" dc:"文件列表"`
}

type ReadFileReq struct {
	g.Meta   `path:"compose/files/read" method:"GET" tags:"Compose" summary:"读取文件内容"`
	FilePath string `json:"file_path" v:"required" dc:"文件路径"`
}

type ReadFileRes struct {
	Content string `json:"content" dc:"文件内容"`
}

type CreateFileReq struct {
	g.Meta   `path:"compose/files" method:"POST" tags:"Compose" summary:"创建文件或目录"`
	DirPath  string `json:"dir_path" dc:"目录路径"`
	FileName string `json:"file_name" v:"required" dc:"文件名称"`
	Content  string `json:"content" dc:"文件内容"`
	IsDir    bool   `json:"is_dir" dc:"是否目录"`
}

type CreateFileRes struct{}

type UpdateFileReq struct {
	g.Meta   `path:"compose/files" method:"PUT" tags:"Compose" summary:"更新文件内容"`
	FilePath string `json:"file_path" v:"required" dc:"文件路径"`
	Content  string `json:"content" v:"required" dc:"文件内容"`
}

type UpdateFileRes struct{}

type DeleteFileReq struct {
	g.Meta   `path:"compose/files" method:"DELETE" tags:"Compose" summary:"删除文件或目录"`
	FilePath string `json:"file_path" v:"required" dc:"文件路径"`
}

type DeleteFileRes struct{}

type ValidateYamlReq struct {
	g.Meta   `path:"compose/validate" method:"POST" tags:"Compose" summary:"验证yaml配置"`
	YamlPath string `json:"yaml_path" v:"required" dc:"yaml文件路径"`
}

type ValidateYamlContentReq struct {
	g.Meta      `path:"compose/validate-content" method:"POST" tags:"Compose" summary:"验证yaml内容"`
	YamlContent string `json:"yaml_content" v:"required" dc:"yaml内容"`
}

type ValidateYamlContentRes = ValidateYamlRes

type ValidateYamlRes struct {
	Valid    bool     `json:"valid" dc:"是否有效"`
	Errors   []string `json:"errors" dc:"错误列表"`
	Warnings []string `json:"warnings" dc:"警告列表"`
}

package docker

type ImagesRes struct {
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	ImageID    string `json:"image_id"`
	Size       string `json:"size"`
	Created    string `json:"created"`
}

type ContainersRes struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Image   string `json:"image"`
	Status  string `json:"status"`
	Ports   string `json:"ports"`
	Command string `json:"command"`
}

type NetworksRes struct {
	Name    string `json:"name"`
	ID      string `json:"id"`
	Driver  string `json:"driver"`
	Scope   string `json:"scope"`
	Subnet  string `json:"subnet"`
	Gateway string `json:"gateway"`
}

type VolumesRes struct {
	Name       string            `json:"name"`
	Driver     string            `json:"driver"`
	Mountpoint string            `json:"mountpoint"`
	Labels     map[string]string `json:"labels"`
}

type SystemInfoRes struct {
	ServerVersion string `json:"server_version"`
	KernelVersion string `json:"kernel_version"`
	OS            string `json:"os"`
	Architecture  string `json:"architecture"`
	CPUs          int    `json:"cpus"`
	TotalMemory   int64  `json:"total_memory"`
	DockerRootDir string `json:"docker_root_dir"`
}

// DiskUsageRes 磁盘使用情况

type DiskUsageRes struct {
	LayersSize int64 `json:"layers_size"`
	Containers int   `json:"containers"`
	Images     int   `json:"images"`
	Volumes    int   `json:"volumes"`
	BuildCache int   `json:"build_cache"`
}

// VersionRes 版本信息

type VersionRes struct {
	Version       string `json:"version"`
	APIVersion    string `json:"api_version"`
	MinAPIVersion string `json:"min_api_version"`
	Os            string `json:"os"`
	Arch          string `json:"arch"`
}

// SearchImageRes 搜索镜像结果

type SearchImageRes struct {
	Name        string `json:"name"`
	StarCount   int    `json:"star_count"`
	IsOfficial  bool   `json:"is_official"`
	Description string `json:"description"`
}

// RegistryMirror 镜像仓库配置
type RegistryMirror struct {
	URL      string `json:"url"`
	Insecure bool   `json:"insecure"`
}

// AddRegistryMirrorReq 添加镜像仓库请求
type AddRegistryMirrorReq struct {
	Mirrors  []string `json:"mirrors"`  // 镜像仓库地址列表
	Insecure bool     `json:"insecure"` // 是否为不安全仓库（http）
}

// DaemonConfig Docker daemon.json 配置结构
type DaemonConfig struct {
	RegistryMirrors    []string `json:"registry-mirrors,omitempty"`
	InsecureRegistries []string `json:"insecure-registries,omitempty"`
}

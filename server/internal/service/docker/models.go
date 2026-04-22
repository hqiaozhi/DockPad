package docker

type ImagesRes struct {
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	ImageID    string `json:"image_id"`
	Size       string `json:"size"`
	Created    string `json:"created"`
}

type ImageInspectResult map[string]interface{}

type ContainersRes struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Image   string `json:"image"`
	Status  string `json:"status"`
	Ports   string `json:"ports"`
	Command string `json:"command"`
}

type ContainerInspectResult map[string]interface{}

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
	ServerVersion     string `json:"server_version"`
	KernelVersion     string `json:"kernel_version"`
	OS                string `json:"os"`
	Architecture      string `json:"architecture"`
	CPUs              int    `json:"cpus"`
	TotalMemory       int64  `json:"total_memory"`
	DockerRootDir     string `json:"docker_root_dir"`
	Containers        int    `json:"containers"`
	RunningContainers int    `json:"running_containers"`
	PausedContainers  int    `json:"paused_containers"`
	StoppedContainers int    `json:"stopped_containers"`
	Images            int    `json:"images"`
	Volumes           int    `json:"volumes"`
	Networks          int    `json:"networks"`
	BuildCache        int    `json:"build_cache"`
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

// PushProgressRes 推送进度响应
type PushProgressRes struct {
	ID              string `json:"id"`
	Status          string `json:"status"`
	Progress        string `json:"progress"`
	ProgressDetail  ProgressDetail `json:"progressDetail"`
	Error           string `json:"error,omitempty"`
}

// ProgressDetail 进度详情
type ProgressDetail struct {
	Current int64 `json:"current"`
	Total   int64 `json:"total"`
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

// HostConfig 容器主机配置（资源限制等）
type HostConfig struct {
	Memory         int64    `json:"memory"`          // 内存限制（字节），0 表示不限制
	MemorySwap     int64    `json:"memory_swap"`     // 内存+Swap限制
	CPUPeriod      int64    `json:"cpu_period"`      // CPU CFS周期
	CPUQuota       int64    `json:"cpu_quota"`       // CPU CFS配额
	CPUShares      int64    `json:"cpu_shares"`      // CPU权重
	CPUCount       int64    `json:"cpu_count"`       // CPU核心数
	BlkioWeight    int64    `json:"blkio_weight"`    // IO权重
	RestartPolicy  string   `json:"restart_policy"`  // 重启策略: no, always, unless-stopped, on-failure
	RestartCount   int      `json:"restart_count"`   // 失败重启次数（on-failure 时使用）
	Privileged     bool     `json:"privileged"`      // 特权模式
	CapAdd         []string `json:"cap_add"`         // 添加Linux capabilities
	CapDrop        []string `json:"cap_drop"`        // 删除Linux capabilities
	GroupAdd       []string `json:"group_add"`       // 补充组
	UsernsMode     string   `json:"userns_mode"`     // User namespace模式
	ReadonlyRootfs bool     `json:"readonly_rootfs"` // 只读根文件系统
	SecurityOpt    []string `json:"security_opt"`    // 安全选项（SELinux, AppArmor等）
	IPCMode        string   `json:"ipc_mode"`        // IPC模式
	PIDMode        string   `json:"pid_mode"`        // PID模式
	UTSMode        string   `json:"uts_mode"`        // UTS模式
	DNSServers     []string `json:"dns_servers"`     // DNS服务器
	DNSSearch      []string `json:"dns_search"`      // DNS搜索域
	ExtraHosts     []string `json:"extra_hosts"`     // 额外hosts映射
	VolumesFrom    []string `json:"volumes_from"`    // 从其他容器继承卷
	NetworkMode    string   `json:"network_mode"`    // 网络模式
}

// MountPoint 存储挂载配置
type MountPoint struct {
	Source      string `json:"source"`      // 主机路径或卷名
	Destination string `json:"destination"` // 容器内挂载点
	Mode        string `json:"mode"`        // 挂载模式(ro,rw)
	Type        string `json:"type"`        // 挂载类型: bind, volume, tmpfs
}

// PortBinding 端口映射配置
type PortBinding struct {
	HostPort      string `json:"host_port"`      // 主机端口
	HostIP        string `json:"host_ip"`        // 主机IP
	ContainerPort string `json:"container_port"` // 容器端口
	Protocol      string `json:"protocol"`       // 协议: tcp, udp
}

// EnvironmentVariable 环境变量
type EnvironmentVariable struct {
	Key   string `json:"key"`   // 变量名
	Value string `json:"value"` // 变量值
}

// CreateContainerConfig 创建容器完整配置
type CreateContainerConfig struct {
	Image    string                // 镜像（必填）
	Name     string                // 容器名称（可选）
	Command  []string              // 启动命令（可选）
	WorkDir  string                // 工作目录（可选）
	Env      []EnvironmentVariable // 环境变量（可选）
	Ports    []PortBinding         // 端口映射（可选）
	Mounts   []MountPoint          // 存储挂载（可选）
	Networks []string              // 加入的网络列表（可选）
	Labels   map[string]string     // 标签（可选）

	Memory        int64  // 内存限制，字节（可选，0表示不限制）
	MemorySwap    int64  // 内存+Swap限制（可选）
	CPUCount      int64  // CPU核心数（可选）
	CPUShares     int64  // CPU权重（可选）
	CPUQuota      int64  // CPU配额（可选）
	BlkioWeight   int64  // IO权重（可选）
	RestartPolicy string // 重启策略: no/always/unless-stopped/on-failure（可选，默认no）

	Privileged     bool     // 特权模式（可选，默认false）
	ReadonlyRootfs bool     // 只读根文件系统（可选，默认false）
	CapAdd         []string // 添加Linux capabilities（可选）
	CapDrop        []string // 删除Linux capabilities（可选）
	GroupAdd       []string // 补充组（可选）
	SecurityOpt    []string // 安全选项（可选）

	IPCMode    string   // IPC模式（可选）
	PIDMode    string   // PID模式（可选）
	UTSMode    string   // UTS模式（可选）
	DNSServers []string // DNS服务器（可选）
	DNSSearch  []string // DNS搜索域（可选）
	ExtraHosts []string // 额外hosts映射（可选）
}

// CreateContainerResponse 创建容器响应
type CreateContainerResponse struct {
	ContainerID string `json:"container_id"`
	Name        string `json:"name"`
	Warning     string `json:"warning"` // 警告信息（如有）
}

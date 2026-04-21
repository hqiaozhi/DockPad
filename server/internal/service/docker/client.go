package docker

import (
	"context"

	"github.com/docker/cli/cli/command"
	"github.com/docker/compose/v5/pkg/api"
	"github.com/docker/compose/v5/pkg/compose"
	"github.com/moby/moby/client"
)

type IDockerService interface {
	// docker启动/停止/重启（基于systemctl的）
	StartDockerService() error
	StopDockerService() error
	RestartDockerService() error
	CheckDockerServiceStatus() (string, error)

	// 镜像仓库配置管理
	GetRegistryMirrors() ([]RegistryMirror, error)
	AddRegistryMirrors(req AddRegistryMirrorReq) error
	RemoveRegistryMirror(mirror string) error
	SetRegistryMirrors(mirrors []RegistryMirror) error

	// 登录管理
	Login(ctx context.Context, username, password, serverAddress string) error
	LoginWithAuth(serverAddress, auth string) error
	Logout(ctx context.Context, serverAddress string) error
	GetLoggedInRegistries() ([]string, error)

	// 本地镜像管理
	ListImages(ctx context.Context) ([]ImagesRes, error)
	PullImage(ctx context.Context, image string) error
	PushImage(ctx context.Context, image string) error
	RemoveImage(ctx context.Context, image string) error
	InspectImage(ctx context.Context, image string) (ImagesRes, error)
	TagImage(ctx context.Context, source, target string) error

	// 远程仓库镜像获取
	SearchRemoteImages(ctx context.Context, repository string) ([]SearchImageRes, error)

	// 容器管理
	ListContainers(ctx context.Context) ([]ContainersRes, error)
	CreateContainer(ctx context.Context, config map[string]interface{}) (string, error)
	StartContainer(ctx context.Context, containerID string) error
	StopContainer(ctx context.Context, containerID string) error
	RestartContainer(ctx context.Context, containerID string) error
	RemoveContainer(ctx context.Context, containerID string) error
	InspectContainer(ctx context.Context, containerID string) (ContainersRes, error)
	// 查看容器日志
	GetContainerLogs(ctx context.Context, containerID string) (string, error)
	// 进入容器
	ExecContainer(ctx context.Context, containerID string, command []string) (client.HijackedResponse, error)
	ExecContainerInteractive(ctx context.Context, containerID string, command []string, rows, cols int) (*client.HijackedResponse, error)

	// 网络管理
	ListNetworks(ctx context.Context) ([]NetworksRes, error)
	CreateNetwork(ctx context.Context, name string) (string, error)
	RemoveNetwork(ctx context.Context, networkID string) error
	InspectNetwork(ctx context.Context, networkID string) (NetworksRes, error)

	// 卷管理
	ListVolumes(ctx context.Context) ([]VolumesRes, error)
	CreateVolume(ctx context.Context, name string) (string, error)
	RemoveVolume(ctx context.Context, volumeName string) error
	InspectVolume(ctx context.Context, volumeName string) (VolumesRes, error)

	// 系统信息
	GetSystemInfo(ctx context.Context) (SystemInfoRes, error)
	GetDiskUsage(ctx context.Context) (DiskUsageRes, error)
	Ping(ctx context.Context) error
	GetVersion(ctx context.Context) (VersionRes, error)

	// compose管理
	ListCompose(ctx context.Context) ([]string, error)
	CreateCompose(ctx context.Context, dirPath string, config map[string]interface{}) (string, error)
	UpCompose(ctx context.Context, yamlPath string) error
	DownCompose(ctx context.Context, projectName string) error
	StartCompose(ctx context.Context, projectName string) error
	StopCompose(ctx context.Context, projectName string) error
	RestartCompose(ctx context.Context, projectName string) error
	RemoveCompose(ctx context.Context, projectName string) error
	LogsCompose(ctx context.Context, projectName string) (string, error)
}

type DockerService struct {
	ctx           context.Context
	Client        *client.Client
	ComposeClient api.Compose
}

func New(ctx context.Context) IDockerService {
	//macos unix:///Users/qzh/.docker/run/docker.sock
	//linux unix:///var/run/docker.sock
	cli, err := client.New(client.WithHost("unix:///Users/qzh/.docker/run/docker.sock"))
	if err != nil {
		panic(err)
	}

	// 创建 compose 客户端
	dockerCLI, err := command.NewDockerCli()
	if err != nil {
		panic(err)
	}
	composeClient, err := compose.NewComposeService(dockerCLI)
	if err != nil {
		panic(err)
	}
	return &DockerService{
		ctx:           ctx,
		Client:        cli,
		ComposeClient: composeClient,
	}
}

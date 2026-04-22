package compose

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/docker/cli/cli/command"
	"github.com/docker/cli/cli/flags"
	"github.com/docker/compose/v5/pkg/api"
	"github.com/docker/compose/v5/pkg/compose"
)

type IComposeService interface {
	GetProjects(ctx context.Context) ([]ProjectInfo, error)
	CreateProject(ctx context.Context, req CreateProjectReq) (*CreateProjectRes, error)
	UpProject(ctx context.Context, yamlPath string) error
	StartProject(ctx context.Context, name string, yamlPath string) error
	StopProject(ctx context.Context, name string, yamlPath string) error
	RecreateProject(ctx context.Context, yamlPath string) error
	DownProject(ctx context.Context, name string, yamlPath string) error
	RestartProject(ctx context.Context, name string, yamlPath string) error
	RemoveProject(ctx context.Context, name string, yamlPath string) error
	GetProjectStatus(ctx context.Context, name string, yamlPath string) (*ServiceStatus, error)
	GetProjectLogs(ctx context.Context, name string, tail int, since string) (string, error)
	InspectProject(ctx context.Context, name string, yamlPath string) (*ProjectInfo, error)

	ListFiles(ctx context.Context, dirPath string) ([]FileInfo, error)
	ReadFile(ctx context.Context, filePath string) (string, error)
	CreateFile(ctx context.Context, req CreateFileReq) error
	UpdateFile(ctx context.Context, req UpdateFileReq) error
	DeleteFile(ctx context.Context, req DeleteFileReq) error
	ValidateYaml(ctx context.Context, yamlPath string) (*ValidateYamlRes, error)
	ValidateYamlContent(ctx context.Context, yamlContent string) (*ValidateYamlRes, error)
}

type ComposeService struct {
	ctx           context.Context
	ComposeClient api.Compose
	DefaultDir    string
}

func expandHomeDir(path string) string {
	if strings.HasPrefix(path, "~/") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(homeDir, path[2:])
	}
	if path == "~" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return homeDir
	}
	return path
}

func New(ctx context.Context, defaultDir string) *ComposeService {
	if defaultDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			homeDir = "."
		}
		defaultDir = filepath.Join(homeDir, ".dockpad", "compose")
	}

	defaultDir = expandHomeDir(defaultDir)

	absDefaultDir, err := filepath.Abs(defaultDir)
	if err != nil {
		absDefaultDir = defaultDir
	}

	if mkdirErr := os.MkdirAll(absDefaultDir, 0755); mkdirErr != nil {
		homeDir, homeErr := os.UserHomeDir()
		if homeErr != nil {
			homeDir = "."
		}
		absDefaultDir = filepath.Join(homeDir, ".dockpad", "compose")
		_ = os.MkdirAll(absDefaultDir, 0755)
		absDefaultDir, _ = filepath.Abs(absDefaultDir)
	}

	dockerCLI, err := command.NewDockerCli()
	if err != nil {
		panic(err)
	}

	clientOpts := flags.NewClientOptions()
	err = dockerCLI.Initialize(clientOpts)
	if err != nil {
		panic(err)
	}

	composeClient, err := compose.NewComposeService(dockerCLI)
	if err != nil {
		panic(err)
	}

	return &ComposeService{
		ctx:           ctx,
		ComposeClient: composeClient,
		DefaultDir:    absDefaultDir,
	}
}

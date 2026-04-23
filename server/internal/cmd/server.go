package cmd

import (
	"DockPad/internal/controller/auth"
	"DockPad/internal/controller/compose"
	"DockPad/internal/controller/containers"
	"DockPad/internal/controller/docker"
	"DockPad/internal/controller/images"
	"DockPad/internal/controller/networks"
	"DockPad/internal/controller/registry"
	controllerService "DockPad/internal/controller/service"
	"DockPad/internal/controller/system"
	"DockPad/internal/controller/user"
	"DockPad/internal/controller/volumes"
	"DockPad/internal/middleware"
	"DockPad/internal/service"
	"context"
	"fmt"
	"os"
	"path/filepath"

	_ "DockPad/internal/packed"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/urfave/cli/v3"
)

type server struct {
}

func NewServer() *server {
	return &server{}
}
func (m *server) Run() *cli.Command {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	defaultDir := filepath.Join(homeDir, ".dockpad", "compose")

	return &cli.Command{
		Name:   "run",
		Usage:  "Run the server",
		Action: m.runApp,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "addr",
				Usage: "server address（eg :8080 or 0.0.0.0:8080）",
			},
			&cli.StringFlag{
				Name:  "config",
				Usage: "config file",
			},
			&cli.StringFlag{
				Name:        "work-dir",
				Value:       defaultDir,
				DefaultText: "~/.dockpad/compose",
				Usage:       "compose work directory",
			},
			&cli.BoolFlag{
				Name:        "enroll",
				Value:       false,
				DefaultText: "false",
				Usage:       "enroll mode",
			},
		},
	}
}

func (m *server) runApp(ctx context.Context, cmd *cli.Command) error {
	fmt.Println("Running...")
	SetConfigPath(cmd)
	service.NewService(ctx, cmd)
	s := g.Server()
	SetServerAddress(ctx, s, cmd)

	// 设置静态服务（web）
	// 这里是打包最终的目录
	// 例如命令：gf pack resource/public/html/dist internal/packed/data.go -n packed
	// resource/public/html/dist的最后的目录为dist
	// 需要导入 _ "DockPad/internal/packed" 才能直接使用
	s.SetServerRoot("dist") // 设置后访问 / 即可访问到dist下的静态资源
	// 重写(结合前端的路由和路由模式来设置)
	s.SetRewriteMap(map[string]string{
		"/register":            "/",
		"/admin":               "/",
		"/admin/containers":    "/",
		"/admin/compose":       "/",
		"/admin/images":        "/",
		"/admin/volumes":       "/",
		"/admin/networks":      "/",
		"/admin/registries":    "/",
		"/admin/settings/user": "/",
		"/admin/settings/totp": "/",
	})

	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		// 中间件
		group.Middleware(
			ghttp.MiddlewareHandlerResponse,
			middleware.Auth,
			middleware.CORS,
		)
		// 绑定路由对象
		group.Bind(
			auth.NewV1(),
			user.NewV1(),
			compose.NewV1(),
			containers.NewV1(),
			docker.NewV1(),
			images.NewV1(),
			networks.NewV1(),
			registry.NewV1(),
			volumes.NewV1(),
			controllerService.NewV1(),
			system.NewV1(),
		)
	})
	s.Run()
	return nil
}

// 指定配置文件路径
func SetConfigPath(cmd *cli.Command) {
	configPath := cmd.String("config")
	if configPath != "" {
		dir, fileName := filepath.Split(configPath)
		adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
		if !ok {
			panic("config adapter is not file adapter")
		}
		if err := adapter.SetPath(dir); err != nil {
			panic(err)
		}
		adapter.SetFileName(fileName)
	}
}

func SetServerAddress(ctx context.Context, s *ghttp.Server, cmd *cli.Command) {
	addr := cmd.String("addr")
	if addr != "" {
		s.SetAddr(addr)
	} else {
		address := g.Cfg().MustGet(ctx, "server.address", ":8080").String()
		s.SetAddr(address)
	}
}

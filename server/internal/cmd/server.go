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
	"github.com/urfave/cli/v3"
)

type server struct {
}

func NewServer() *server {
	return &server{}
}
func (m *server) Run() *cli.Command {
	// 自动获取家目录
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
				Name:    "work-dir",
				Value:   defaultDir,
				Aliases: []string{"dir"},
				Usage:   "work directory for compose files",
			},
		},
	}
}

func (m *server) runApp(ctx context.Context, cmd *cli.Command) error {
	fmt.Println("Running...")
	service.NewService(ctx, cmd)
	s := g.Server()

	// 设置静态服务（web）
	// 这里是打包最终的目录
	// 例如命令：gf pack resource/public/html/dist internal/packed/data.go -n packed
	// resource/public/html/dist的最后的目录为dist
	// 需要导入 _ "DockPad/internal/packed" 才能直接使用
	s.SetServerRoot("dist") // 设置后访问 / 即可访问到dist下的静态资源
	// 重写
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
			// middleware.Auth,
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

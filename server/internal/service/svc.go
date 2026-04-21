package service

import (
	"DockPad/internal/service/compose"
	"DockPad/internal/service/docker"
	"DockPad/internal/service/jwt"
	"DockPad/internal/service/sqlite"
	"context"
	"os"
	"path/filepath"
)

var SVC = &Service{}

type Service struct {
	ctx           context.Context
	MySQL         sqlite.MySQLer
	Jwt           *jwt.Jwt
	DockerService docker.IDockerService
	ComposeService compose.IComposeService
}

func NewService(ctx context.Context) *Service {
	SVC.ctx = ctx
	SVC.MySQL = sqlite.New(ctx)
	SVC.Jwt = jwt.New(ctx)
	SVC.DockerService = docker.New(ctx)

	defaultDir := os.Getenv("DOCKPAD_COMPOSE_DIR")
	if defaultDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			homeDir = "."
		}
		defaultDir = filepath.Join(homeDir, ".dockpad", "compose")
	}
	SVC.ComposeService = compose.New(ctx, defaultDir)

	return SVC
}
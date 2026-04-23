package service

import (
	"DockPad/internal/service/compose"
	"DockPad/internal/service/docker"
	"DockPad/internal/service/jwt"
	"DockPad/internal/service/sqlite"
	"context"

	"github.com/urfave/cli/v3"
)

var SVC = &Service{}

type Service struct {
	Ctx            context.Context
	Cmd            *cli.Command
	MySQL          sqlite.MySQLer
	Jwt            *jwt.Jwt
	DockerService  docker.IDockerService
	ComposeService compose.IComposeService
}

func NewService(ctx context.Context, cmd *cli.Command) *Service {
	SVC.Ctx = ctx
	SVC.Cmd = cmd
	SVC.MySQL = sqlite.New(ctx)
	SVC.Jwt = jwt.New(ctx)
	SVC.DockerService = docker.New(ctx)

	SVC.ComposeService = compose.New(ctx, cmd)

	return SVC
}

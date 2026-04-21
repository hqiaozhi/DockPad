package service

import (
	"DockPad/internal/service/docker"
	"DockPad/internal/service/jwt"
	"DockPad/internal/service/sqlite"
	"context"
)

var SVC = &Service{}

type Service struct {
	ctx           context.Context
	MySQL         sqlite.MySQLer
	Jwt           *jwt.Jwt
	DockerService docker.IDockerService
}

func NewService(ctx context.Context) *Service {
	SVC.ctx = ctx
	// 初始化数据库
	SVC.MySQL = sqlite.New(ctx)
	// 初始化JWT
	SVC.Jwt = jwt.New(ctx)
	// 初始化Docker服务
	SVC.DockerService = docker.New(ctx)

	return SVC
}

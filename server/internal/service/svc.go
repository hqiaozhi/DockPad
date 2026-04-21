package service

import (
	"DockPad/internal/service/jwt"
	"DockPad/internal/service/sqlite"
	"context"
)

var SVC = &Service{}

type Service struct {
	ctx   context.Context
	MySQL sqlite.MySQLer
	Jwt   *jwt.Jwt
}

func NewService(ctx context.Context) *Service {
	SVC.ctx = ctx
	SVC.MySQL = sqlite.New(ctx)
	SVC.Jwt = jwt.New(ctx)
	return SVC
}

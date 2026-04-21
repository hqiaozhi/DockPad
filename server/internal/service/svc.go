package service

import (
	"DockPad/internal/service/jwt"
	"DockPad/internal/service/mysql"
	"context"
)

var SVC = &Service{}

type Service struct {
	ctx   context.Context
	MySQL mysql.MySQLer
	Jwt   *jwt.Jwt
}

func NewService(ctx context.Context) *Service {
	SVC.ctx = ctx
	SVC.MySQL = mysql.New(ctx)
	SVC.Jwt = jwt.New(ctx)
	return SVC
}

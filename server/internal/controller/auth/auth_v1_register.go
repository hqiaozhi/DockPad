package auth

import (
	"context"

	"DockPad/api/auth/v1"
)

func (c *ControllerV1) Register(ctx context.Context, req *v1.RegisterReq) (res *v1.RegisterRes, err error) {
	userId, err := c.authLogic.Register(ctx, req.Username, req.Password, req.Nickname, req.Email)
	if err != nil {
		return nil, err
	}
	return &v1.RegisterRes{UserId: userId}, nil
}

package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) Ping(ctx context.Context, req *v1.PingReq) (res *v1.PingRes, err error) {
	err = c.dockerLogic.Ping(ctx)
	if err != nil {
		return &v1.PingRes{Success: false}, nil
	}
	return &v1.PingRes{Success: true}, nil
}

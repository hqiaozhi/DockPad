package containers

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"DockPad/api/containers/v1"
)

func (c *ControllerV1) CreateTerminal(ctx context.Context, req *v1.CreateTerminalReq) (res *v1.CreateTerminalRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}

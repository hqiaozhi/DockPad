package containers

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"DockPad/api/containers/v1"
)

func (c *ControllerV1) Terminal(ctx context.Context, req *v1.TerminalReq) (res *v1.TerminalRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}

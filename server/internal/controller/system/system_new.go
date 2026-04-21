package system

import (
	"DockPad/api/system"
	systemLogic "DockPad/internal/logic/system"
)

type ControllerV1 struct {
	logic *systemLogic.System
}

func NewV1() system.ISystemV1 {
	return &ControllerV1{
		logic: systemLogic.New(),
	}
}

package compose

import (
	"DockPad/api/compose"
	composeLogic "DockPad/internal/logic/compose"
)

type ControllerV1 struct {
	logic *composeLogic.Compose
}

func NewV1() compose.IComposeV1 {
	return &ControllerV1{
		logic: composeLogic.New(),
	}
}

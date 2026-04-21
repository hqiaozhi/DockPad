package networks

import (
	"DockPad/api/networks"
	networksLogic "DockPad/internal/logic/networks"
)

type ControllerV1 struct {
	logic *networksLogic.Networks
}

func NewV1() networks.INetworksV1 {
	return &ControllerV1{
		logic: networksLogic.New(),
	}
}

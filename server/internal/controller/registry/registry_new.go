package registry

import (
	"DockPad/api/registry"
	registryLogic "DockPad/internal/logic/registry"
)

type ControllerV1 struct {
	logic *registryLogic.Registry
}

func NewV1() registry.IRegistryV1 {
	return &ControllerV1{
		logic: registryLogic.New(),
	}
}

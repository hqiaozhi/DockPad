package volumes

import (
	"DockPad/api/volumes"
	volumesLogic "DockPad/internal/logic/volumes"
)

type ControllerV1 struct {
	logic *volumesLogic.Volumes
}

func NewV1() volumes.IVolumesV1 {
	return &ControllerV1{
		logic: volumesLogic.New(),
	}
}

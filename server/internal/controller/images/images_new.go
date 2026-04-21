package images

import (
	"DockPad/api/images"
	imagesLogic "DockPad/internal/logic/images"
)

type ControllerV1 struct {
	logic *imagesLogic.Images
}

func NewV1() images.IImagesV1 {
	return &ControllerV1{
		logic: imagesLogic.New(),
	}
}

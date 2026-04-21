package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) GetVersion(ctx context.Context, req *v1.GetVersionReq) (res *v1.GetVersionRes, err error) {
	result, err := c.dockerLogic.GetVersion(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.GetVersionRes{
		Version:       result.Version,
		APIVersion:    result.APIVersion,
		MinAPIVersion: result.MinAPIVersion,
		Os:            result.Os,
		Arch:          result.Arch,
	}, nil
}

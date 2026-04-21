package docker

import (
	"context"

	"DockPad/api/docker/v1"
)

func (c *ControllerV1) GetRegistryMirrors(ctx context.Context, req *v1.GetRegistryMirrorsReq) (res *v1.GetRegistryMirrorsRes, err error) {
	result, err := c.dockerLogic.GetRegistryMirrors(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]v1.RegistryMirror, len(result))
	for i := 0; i < len(result); i++ {
		list[i] = v1.RegistryMirror{
			URL:      result[i].URL,
			Insecure: result[i].Insecure,
		}
	}

	return &v1.GetRegistryMirrorsRes{List: list}, nil
}

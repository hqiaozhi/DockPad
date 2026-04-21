package registry

import (
	"context"

	"DockPad/api/registry/v1"
)

func (c *ControllerV1) GetRegistryMirrors(ctx context.Context, req *v1.GetRegistryMirrorsReq) (res *v1.GetRegistryMirrorsRes, err error) {
	result, err := c.logic.GetRegistryMirrors(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]v1.RegistryMirror, len(result))
	for i := range result {
		list[i] = v1.RegistryMirror{
			URL:      result[i].URL,
			Insecure: result[i].Insecure,
		}
	}

	return &v1.GetRegistryMirrorsRes{List: list}, nil
}
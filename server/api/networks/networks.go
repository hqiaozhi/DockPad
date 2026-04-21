// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package networks

import (
	"context"

	"DockPad/api/networks/v1"
)

type INetworksV1 interface {
	GetNetworks(ctx context.Context, req *v1.GetNetworksReq) (res *v1.GetNetworksRes, err error)
	GetNetwork(ctx context.Context, req *v1.GetNetworkReq) (res *v1.GetNetworkRes, err error)
	CreateNetwork(ctx context.Context, req *v1.CreateNetworkReq) (res *v1.CreateNetworkRes, err error)
	RemoveNetwork(ctx context.Context, req *v1.RemoveNetworkReq) (res *v1.RemoveNetworkRes, err error)
}

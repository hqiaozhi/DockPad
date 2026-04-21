package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GetNetworksReq struct {
	g.Meta `path:"docker/networks/" method:"GET" tags:"Docker" summary:"获取网络列表"`
}

type GetNetworksRes struct {
	List []NetworkItem `json:"list" dc:"网络列表"`
}

type NetworkItem struct {
	Name    string `json:"name" dc:"网络名称"`
	ID      string `json:"id" dc:"网络ID"`
	Driver  string `json:"driver" dc:"驱动类型"`
	Scope   string `json:"scope" dc:"作用域"`
	Subnet  string `json:"subnet" dc:"子网"`
	Gateway string `json:"gateway" dc:"网关"`
}

type GetNetworkReq struct {
	g.Meta `path:"docker/networks/:id" method:"GET" tags:"Docker" summary:"获取网络详情"`
	Id     string `json:"id" dc:"网络ID"`
}

type GetNetworkRes struct {
	NetworkItem
}

type CreateNetworkReq struct {
	g.Meta  `path:"docker/networks/" method:"POST" tags:"Docker" summary:"创建网络"`
	Name    string `json:"name" v:"required" dc:"网络名称"`
	Driver  string `json:"driver" dc:"驱动类型" df:"bridge"`
	Subnet  string `json:"subnet" dc:"子网"`
	Gateway string `json:"gateway" dc:"网关"`
}

type CreateNetworkRes struct {
	NetworkID string `json:"network_id" dc:"网络ID"`
}

type RemoveNetworkReq struct {
	g.Meta `path:"docker/networks/:id" method:"DELETE" tags:"Docker" summary:"删除网络"`
	Id     string `json:"id" dc:"网络ID"`
}

type RemoveNetworkRes struct{}

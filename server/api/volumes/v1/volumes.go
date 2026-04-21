package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type VolumeItem struct {
	Name       string            `json:"name" dc:"卷名称"`
	Driver     string            `json:"driver" dc:"驱动类型"`
	Mountpoint string            `json:"mountpoint" dc:"挂载点"`
	Labels     map[string]string `json:"labels" dc:"标签"`
}

type GetVolumesReq struct {
	g.Meta `path:"volumes/" method:"GET" tags:"Volumes" summary:"获取卷列表"`
}

type GetVolumesRes struct {
	List []VolumeItem `json:"list" dc:"卷列表"`
}

type GetVolumeReq struct {
	g.Meta `path:"volumes/:name" method:"GET" tags:"Volumes" summary:"获取卷详情"`
	Name   string `json:"name" dc:"卷名称"`
}

type GetVolumeRes struct {
	VolumeItem
}

type CreateVolumeReq struct {
	g.Meta  `path:"volumes/" method:"POST" tags:"Volumes" summary:"创建卷"`
	Name    string `json:"name" v:"required" dc:"卷名称"`
	Driver  string `json:"driver" dc:"驱动类型" df:"local"`
}

type CreateVolumeRes struct {
	VolumeName string `json:"volume_name" dc:"卷名称"`
}

type RemoveVolumeReq struct {
	g.Meta `path:"volumes/:name" method:"DELETE" tags:"Volumes" summary:"删除卷"`
	Name   string `json:"name" dc:"卷名称"`
}

type RemoveVolumeRes struct{}
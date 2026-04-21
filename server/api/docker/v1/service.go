package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GetImagesReq struct {
	g.Meta `path:"docker/images/" method:"GET" tags:"Docker" summary:"获取本地镜像列表"`
}

type GetImagesRes struct {
	List []ImageItem `json:"list" dc:"镜像列表"`
}

type ImageItem struct {
	Repository string `json:"repository" dc:"仓库"`
	Tag        string `json:"tag" dc:"标签"`
	ImageID    string `json:"image_id" dc:"镜像ID"`
	Size       string `json:"size" dc:"大小"`
	Created    string `json:"created" dc:"创建时间"`
}

type GetImageReq struct {
	g.Meta `path:"docker/images/:name" method:"GET" tags:"Docker" summary:"获取镜像详情"`
	Name   string `json:"name" dc:"镜像名称"`
}

type GetImageRes struct {
	ImageItem
}

type RemoveImageReq struct {
	g.Meta `path:"docker/images/:name" method:"DELETE" tags:"Docker" summary:"删除镜像"`
	Name   string `json:"name" dc:"镜像名称"`
}

type RemoveImageRes struct{}

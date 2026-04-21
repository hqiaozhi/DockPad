package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type PullImageReq struct {
	g.Meta `path:"docker/images/pull" method:"POST" tags:"Docker" summary:"拉取镜像"`
	Image  string `json:"image" v:"required" dc:"镜像名称"`
}

type PullImageRes struct{}

type PushImageReq struct {
	g.Meta `path:"docker/images/push" method:"POST" tags:"Docker" summary:"推送镜像"`
	Image  string `json:"image" v:"required" dc:"镜像名称"`
}

type PushImageRes struct{}

type TagImageReq struct {
	g.Meta  `path:"docker/images/:name/tag" method:"POST" tags:"Docker" summary:"为镜像打标签"`
	Name    string `json:"name" dc:"源镜像名称"`
	Target  string `json:"target" v:"required" dc:"目标镜像"`
}

type TagImageRes struct{}

type SearchImageReq struct {
	g.Meta      `path:"docker/images/search" method:"GET" tags:"Docker" summary:"搜索远程镜像"`
	Repository  string `json:"repository" v:"required" dc:"搜索关键词"`
}

type SearchImageRes struct {
	List []ImageSearchItem `json:"list" dc:"镜像列表"`
}

type ImageSearchItem struct {
	Name        string `json:"name" dc:"镜像名称"`
	StarCount   int    `json:"star_count" dc:"星标数"`
	IsOfficial  bool   `json:"is_official" dc:"是否官方镜像"`
	Description string `json:"description" dc:"描述"`
}

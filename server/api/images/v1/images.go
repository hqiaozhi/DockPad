package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type ImageItem struct {
	Repository string `json:"repository" dc:"仓库"`
	Tag        string `json:"tag" dc:"标签"`
	ImageID    string `json:"image_id" dc:"镜像ID"`
	Size       string `json:"size" dc:"大小"`
	Created    string `json:"created" dc:"创建时间"`
}

type GetImagesReq struct {
	g.Meta `path:"images/" method:"GET" tags:"Images" summary:"获取本地镜像列表"`
}

type GetImagesRes struct {
	List []ImageItem `json:"list" dc:"镜像列表"`
}

type GetImageReq struct {
	g.Meta `path:"images/:name" method:"GET" tags:"Images" summary:"获取镜像详情"`
	Name   string `json:"name" dc:"镜像名称"`
}

type GetImageRes struct {
	Data map[string]interface{} `json:"data"`
}

type RemoveImageReq struct {
	g.Meta `path:"images/:name" method:"DELETE" tags:"Images" summary:"删除镜像"`
	Name   string `json:"name" dc:"镜像名称"`
}

type RemoveImageRes struct{}

type PullImageReq struct {
	g.Meta `path:"images/pull" method:"POST" tags:"Images" summary:"拉取镜像"`
	Image  string `json:"image" v:"required" dc:"镜像名称"`
}

type PullImageRes struct{}

type StartPullReq struct {
	g.Meta `path:"images/pull-start" method:"POST" tags:"Images" summary:"开始拉取镜像(带进度)"`
	Image  string `json:"image" v:"required" dc:"镜像名称"`
}

type StartPullRes struct{}

type GetPullProgressReq struct {
	g.Meta `path:"images/pull-progress" method:"GET" tags:"Images" summary:"获取拉取进度"`
	Image  string `json:"image" v:"required" dc:"镜像名称"`
}

type GetPullProgressRes struct {
	Status   string             `json:"status"`
	Error    string             `json:"error,omitempty"`
	Done     bool               `json:"done"`
	Progress []PullProgressItem `json:"progress"`
}

type PullProgressItem struct {
	ID             string         `json:"id"`
	Status         string         `json:"status"`
	Progress       string         `json:"progress"`
	ProgressDetail ProgressDetail `json:"progressDetail"`
	Error          string         `json:"error,omitempty"`
}

type ProgressDetail struct {
	Current int64 `json:"current"`
	Total   int64 `json:"total"`
}

type CancelPullReq struct {
	g.Meta `path:"images/pull-cancel" method:"POST" tags:"Images" summary:"取消拉取"`
	Image  string `json:"image" v:"required" dc:"镜像名称"`
}

type CancelPullRes struct {
	Success bool `json:"success"`
}

type PushImageReq struct {
	g.Meta `path:"images/push" method:"POST" tags:"Images" summary:"推送镜像"`
	Image  string `json:"image" v:"required" dc:"镜像名称"`
}

type PushImageRes struct{}

type PushProgressReq struct {
	g.Meta `path:"images/push-start" method:"POST" tags:"Images" summary:"开始推送镜像(带进度)"`
	Image  string `json:"image" v:"required" dc:"镜像名称"`
}

type PushProgressRes struct{}

type GetPushProgressReq struct {
	g.Meta `path:"images/push-progress" method:"GET" tags:"Images" summary:"获取推送进度"`
	Image  string `json:"image" v:"required" dc:"镜像名称"`
}

type GetPushProgressRes struct {
	Status   string             `json:"status"`
	Error    string             `json:"error,omitempty"`
	Done     bool               `json:"done"`
	Progress []PushProgressItem `json:"progress"`
}

type CancelPushReq struct {
	g.Meta `path:"images/push-cancel" method:"POST" tags:"Images" summary:"取消推送"`
	Image  string `json:"image" v:"required" dc:"镜像名称"`
}

type CancelPushRes struct {
	Success bool `json:"success"`
}

type PushProgressItem struct {
	ID             string         `json:"id"`
	Status         string         `json:"status"`
	Progress       string         `json:"progress"`
	ProgressDetail ProgressDetail `json:"progressDetail"`
	Error          string         `json:"error,omitempty"`
}

type TagImageReq struct {
	g.Meta `path:"images/tag" method:"POST" tags:"Images" summary:"为镜像打标签"`
	Name   string `json:"name" v:"required" dc:"源镜像名称"`
	Target string `json:"target" v:"required" dc:"目标镜像"`
}

type TagImageRes struct{}

type ImageSearchItem struct {
	Name        string `json:"name" dc:"镜像名称"`
	StarCount   int    `json:"star_count" dc:"星标数"`
	IsOfficial  bool   `json:"is_official" dc:"是否官方镜像"`
	Description string `json:"description" dc:"描述"`
}

type SearchImageReq struct {
	g.Meta     `path:"images/search" method:"GET" tags:"Images" summary:"搜索远程镜像"`
	Repository string `json:"repository" v:"required" dc:"搜索关键词"`
}

type SearchImageRes struct {
	List []ImageSearchItem `json:"list" dc:"镜像列表"`
}

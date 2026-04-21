package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type LoginRegistryReq struct {
	g.Meta        `path:"docker/registries/login" method:"POST" tags:"Docker" summary:"登录镜像仓库"`
	Username      string `json:"username" v:"required" dc:"用户名"`
	Password      string `json:"password" v:"required" dc:"密码"`
	ServerAddress string `json:"server_address" v:"required" dc:"仓库地址"`
}

type LoginRegistryRes struct{}

type LogoutRegistryReq struct {
	g.Meta        `path:"docker/registries/logout" method:"POST" tags:"Docker" summary:"登出镜像仓库"`
	ServerAddress string `json:"server_address" v:"required" dc:"仓库地址"`
}

type LogoutRegistryRes struct{}

type GetLoggedInRegistriesReq struct {
	g.Meta `path:"docker/registries/" method:"GET" tags:"Docker" summary:"获取已登录的仓库列表"`
}

type GetLoggedInRegistriesRes struct {
	List []string `json:"list" dc:"仓库列表"`
}

type GetRegistryMirrorsReq struct {
	g.Meta `path:"docker/registry/mirrors" method:"GET" tags:"Docker" summary:"获取镜像仓库配置"`
}

type GetRegistryMirrorsRes struct {
	List []RegistryMirror `json:"list" dc:"镜像仓库列表"`
}

type RegistryMirror struct {
	URL      string `json:"url" dc:"仓库地址"`
	Insecure bool   `json:"insecure" dc:"是否不安全仓库"`
}

type AddRegistryMirrorsReq struct {
	g.Meta   `path:"docker/registry/mirrors" method:"POST" tags:"Docker" summary:"添加镜像仓库"`
	Mirrors  []string `json:"mirrors" v:"required" dc:"镜像仓库地址列表"`
	Insecure bool     `json:"insecure" dc:"是否为不安全仓库（http）"`
}

type AddRegistryMirrorsRes struct{}

type RemoveRegistryMirrorReq struct {
	g.Meta  `path:"docker/registry/mirrors" method:"DELETE" tags:"Docker" summary:"删除镜像仓库"`
	Mirror  string `json:"mirror" v:"required" dc:"镜像仓库地址"`
}

type RemoveRegistryMirrorRes struct{}

type SetRegistryMirrorsReq struct {
	g.Meta   `path:"docker/registry/mirrors" method:"PUT" tags:"Docker" summary:"设置镜像仓库列表"`
	Mirrors  []RegistryMirror `json:"mirrors" v:"required" dc:"镜像仓库列表"`
}

type SetRegistryMirrorsRes struct{}

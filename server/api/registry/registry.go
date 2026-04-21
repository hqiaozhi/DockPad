// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package registry

import (
	"context"

	"DockPad/api/registry/v1"
)

type IRegistryV1 interface {
	LoginRegistry(ctx context.Context, req *v1.LoginRegistryReq) (res *v1.LoginRegistryRes, err error)
	LogoutRegistry(ctx context.Context, req *v1.LogoutRegistryReq) (res *v1.LogoutRegistryRes, err error)
	GetLoggedInRegistries(ctx context.Context, req *v1.GetLoggedInRegistriesReq) (res *v1.GetLoggedInRegistriesRes, err error)
	GetRegistryMirrors(ctx context.Context, req *v1.GetRegistryMirrorsReq) (res *v1.GetRegistryMirrorsRes, err error)
	AddRegistryMirrors(ctx context.Context, req *v1.AddRegistryMirrorsReq) (res *v1.AddRegistryMirrorsRes, err error)
	RemoveRegistryMirror(ctx context.Context, req *v1.RemoveRegistryMirrorReq) (res *v1.RemoveRegistryMirrorRes, err error)
	SetRegistryMirrors(ctx context.Context, req *v1.SetRegistryMirrorsReq) (res *v1.SetRegistryMirrorsRes, err error)
}

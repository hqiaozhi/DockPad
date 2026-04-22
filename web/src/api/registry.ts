import request, { BASE_API } from "./request";
import type {
  GetLoggedInRegistriesRes,
  LoginRegistryReq,
  LogoutRegistryReq,
  RemoveRegistryMirrorReq,
  GetRegistryMirrorsRes,
  AddRegistryMirrorsReq,
  SetRegistryMirrorsReq,
} from "@/types/registry";

export const getLoggedInRegistriesAPI = () => {
  return request<GetLoggedInRegistriesRes>({
    url: `${BASE_API}/registries`,
    method: "get",
  }) as unknown as Promise<GetLoggedInRegistriesRes>;
};

export const loginRegistryAPI = (data: LoginRegistryReq) => {
  return request({
    url: `${BASE_API}/registries/login`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const logoutRegistryAPI = (data: LogoutRegistryReq) => {
  return request({
    url: `${BASE_API}/registries/logout`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const getRegistryMirrorsAPI = () => {
  return request<GetRegistryMirrorsRes>({
    url: `${BASE_API}/registry/mirrors`,
    method: "get",
  }) as unknown as Promise<GetRegistryMirrorsRes>;
};

export const addRegistryMirrorsAPI = (data: AddRegistryMirrorsReq) => {
  return request({
    url: `${BASE_API}/registry/mirrors`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const setRegistryMirrorsAPI = (data: SetRegistryMirrorsReq) => {
  return request({
    url: `${BASE_API}/registry/mirrors`,
    method: "put",
    data,
  }) as unknown as Promise<void>;
};

export const removeRegistryMirrorAPI = (params: RemoveRegistryMirrorReq) => {
  return request({
    url: `${BASE_API}/registry/mirrors`,
    method: "delete",
    params,
  }) as unknown as Promise<void>;
};

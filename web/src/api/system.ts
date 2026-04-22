import request, { BASE_API } from "./request";
import type {
  GetDockerServiceStatusRes,
  GetSystemInfoRes,
  PingRes,
  GetVersionRes,
  GetDiskUsageRes,
} from "@/types/system";

export const getDockerServiceStatusAPI = () => {
  return request<GetDockerServiceStatusRes>({
    url: `${BASE_API}/docker/service/status`,
    method: "get",
  }) as unknown as Promise<GetDockerServiceStatusRes>;
};

export const startDockerServiceAPI = () => {
  return request({
    url: `${BASE_API}/docker/service/start`,
    method: "post",
  }) as unknown as Promise<void>;
};

export const stopDockerServiceAPI = () => {
  return request({
    url: `${BASE_API}/docker/service/stop`,
    method: "post",
  }) as unknown as Promise<void>;
};

export const restartDockerServiceAPI = () => {
  return request({
    url: `${BASE_API}/docker/service/restart`,
    method: "post",
  }) as unknown as Promise<void>;
};

export const pingAPI = () => {
  return request<PingRes>({
    url: `${BASE_API}/system/ping`,
    method: "get",
  }) as unknown as Promise<PingRes>;
};

export const getSystemInfoAPI = () => {
  return request<GetSystemInfoRes>({
    url: `${BASE_API}/system/info`,
    method: "get",
  }) as unknown as Promise<GetSystemInfoRes>;
};

export const getVersionAPI = () => {
  return request<GetVersionRes>({
    url: `${BASE_API}/system/version`,
    method: "get",
  }) as unknown as Promise<GetVersionRes>;
};

export const getDiskUsageAPI = () => {
  return request<GetDiskUsageRes>({
    url: `${BASE_API}/system/disk-usage`,
    method: "get",
  }) as unknown as Promise<GetDiskUsageRes>;
};

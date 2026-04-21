import request, { BASE_API } from "./request";
import type {
  CreateComposeReq,
  CreateComposeRes,
  GetComposeProjectsRes,
  RemoveComposeReq,
  DownComposeReq,
  LogsComposeReq,
  LogsComposeRes,
  RestartComposeReq,
  StartComposeReq,
  StopComposeReq,
  UpComposeReq,
} from "@/types/compose";

export const getComposeProjectsAPI = () => {
  return request<GetComposeProjectsRes>({
    url: `${BASE_API}/compose`,
    method: "get",
  }) as unknown as Promise<GetComposeProjectsRes>;
};

export const createComposeAPI = (data: CreateComposeReq) => {
  return request<CreateComposeRes>({
    url: `${BASE_API}/compose`,
    method: "post",
    data,
  }) as unknown as Promise<CreateComposeRes>;
};

export const removeComposeAPI = (params: RemoveComposeReq) => {
  return request({
    url: `${BASE_API}/compose/:name`,
    method: "delete",
    params,
  }) as unknown as Promise<void>;
};

export const downComposeAPI = (data: DownComposeReq) => {
  return request({
    url: `${BASE_API}/compose/${data.name}/down`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const getComposeLogsAPI = (params: LogsComposeReq) => {
  return request<LogsComposeRes>({
    url: `${BASE_API}/compose/${params.name}/logs`,
    method: "get",
    params,
  }) as unknown as Promise<LogsComposeRes>;
};

export const restartComposeAPI = (data: RestartComposeReq) => {
  return request({
    url: `${BASE_API}/compose/${data.name}/restart`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const startComposeAPI = (data: StartComposeReq) => {
  return request({
    url: `${BASE_API}/compose/${data.name}/start`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const stopComposeAPI = (data: StopComposeReq) => {
  return request({
    url: `${BASE_API}/compose/${data.name}/stop`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const upComposeAPI = (data: UpComposeReq) => {
  return request({
    url: `${BASE_API}/compose/${data.name}/up`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};
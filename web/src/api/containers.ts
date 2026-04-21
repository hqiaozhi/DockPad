import request, { BASE_API } from "./request";
import type {
  ContainerItem,
  CreateContainerReq,
  CreateContainerRes,
  GetContainersRes,
  GetContainerRes,
  ExecContainerReq,
  ExecContainerRes,
  GetContainerLogsReq,
  GetContainerLogsRes,
  RestartContainerReq,
  StartContainerReq,
  StopContainerReq,
  RemoveContainerReq,
  CreateTerminalReq,
  CreateTerminalRes,
} from "@/types/container";

export const getContainersAPI = () => {
  return request<GetContainersRes>({
    url: `${BASE_API}/containers`,
    method: "get",
  }) as unknown as Promise<GetContainersRes>;
};

export const createContainerAPI = (data: CreateContainerReq) => {
  return request<CreateContainerRes>({
    url: `${BASE_API}/containers`,
    method: "post",
    data,
  }) as unknown as Promise<CreateContainerRes>;
};

export const getContainerAPI = (params: { id: string }) => {
  return request<GetContainerRes>({
    url: `${BASE_API}/containers/:id`,
    method: "get",
    params,
  }) as unknown as Promise<GetContainerRes>;
};

export const removeContainerAPI = (params: RemoveContainerReq) => {
  return request({
    url: `${BASE_API}/containers/:id`,
    method: "delete",
    params,
  }) as unknown as Promise<void>;
};

export const startContainerAPI = (data: StartContainerReq) => {
  return request({
    url: `${BASE_API}/containers/${data.id}/start`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const stopContainerAPI = (data: StopContainerReq) => {
  return request({
    url: `${BASE_API}/containers/${data.id}/stop`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const restartContainerAPI = (data: RestartContainerReq) => {
  return request({
    url: `${BASE_API}/containers/${data.id}/restart`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const getContainerLogsAPI = (params: GetContainerLogsReq) => {
  return request<GetContainerLogsRes>({
    url: `${BASE_API}/containers/${params.id}/logs`,
    method: "get",
    params,
  }) as unknown as Promise<GetContainerLogsRes>;
};

export const execContainerAPI = (params: ExecContainerReq) => {
  return request<ExecContainerRes>({
    url: `${BASE_API}/containers/${params.id}/exec`,
    method: "get",
    params,
  }) as unknown as Promise<ExecContainerRes>;
};

export const createTerminalAPI = (data: CreateTerminalReq) => {
  return request<CreateTerminalRes>({
    url: `${BASE_API}/terminal/create`,
    method: "post",
    data,
  }) as unknown as Promise<CreateTerminalRes>;
};

export const getTerminalAPI = (params: { sessionId: string }) => {
  return request({
    url: `${BASE_API}/terminal`,
    method: "get",
    params,
  }) as unknown as Promise<void>;
};
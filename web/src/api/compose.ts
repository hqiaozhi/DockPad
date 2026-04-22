import request, { BASE_API } from "./request";
import type {
  CreateFileReq,
  UpdateFileReq,
  DeleteFileReq,
  ListFilesReq,
  ListFilesRes,
  ReadFileReq,
  ReadFileRes,
  CreateProjectReq,
  CreateProjectRes,
  GetProjectsRes,
  RemoveProjectReq,
  DownProjectReq,
  GetProjectLogsReq,
  GetProjectLogsRes,
  RestartProjectReq,
  InspectProjectReq,
  InspectProjectRes,
  GetProjectStatusReq,
  GetProjectStatusRes,
  UpProjectReq,
  ValidateYamlReq,
  ValidateYamlRes,
} from "@/types/compose";

export const listFilesAPI = (params: ListFilesReq) => {
  return request<ListFilesRes>({
    url: `${BASE_API}/compose/files`,
    method: "get",
    params,
  }) as unknown as Promise<ListFilesRes>;
};

export const createFileAPI = (data: CreateFileReq) => {
  return request({
    url: `${BASE_API}/compose/files`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const updateFileAPI = (data: UpdateFileReq) => {
  return request({
    url: `${BASE_API}/compose/files`,
    method: "put",
    data,
  }) as unknown as Promise<void>;
};

export const deleteFileAPI = (params: DeleteFileReq) => {
  return request({
    url: `${BASE_API}/compose/files`,
    method: "delete",
    params,
  }) as unknown as Promise<void>;
};

export const readFileAPI = (params: ReadFileReq) => {
  return request<ReadFileRes>({
    url: `${BASE_API}/compose/files/read`,
    method: "get",
    params,
  }) as unknown as Promise<ReadFileRes>;
};

export const getComposeProjectsAPI = () => {
  return request<GetProjectsRes>({
    url: `${BASE_API}/compose/projects`,
    method: "get",
  }) as unknown as Promise<GetProjectsRes>;
};

export const createComposeProjectAPI = (data: CreateProjectReq) => {
  return request<CreateProjectRes>({
    url: `${BASE_API}/compose/projects`,
    method: "post",
    data,
  }) as unknown as Promise<CreateProjectRes>;
};

export const removeComposeProjectAPI = (params: RemoveProjectReq) => {
  return request({
    url: `${BASE_API}/compose/projects/:name`,
    method: "delete",
    params,
  }) as unknown as Promise<void>;
};

export const downComposeProjectAPI = (data: DownProjectReq) => {
  return request({
    url: `${BASE_API}/compose/projects/:name/down`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const getComposeProjectLogsAPI = (params: GetProjectLogsReq) => {
  return request<GetProjectLogsRes>({
    url: `${BASE_API}/compose/projects/:name/logs`,
    method: "get",
    params,
  }) as unknown as Promise<GetProjectLogsRes>;
};

export const restartComposeProjectAPI = (data: RestartProjectReq) => {
  return request({
    url: `${BASE_API}/compose/projects/:name/restart`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const inspectComposeProjectAPI = (params: InspectProjectReq) => {
  return request<InspectProjectRes>({
    url: `${BASE_API}/compose/projects/:name/inspect`,
    method: "get",
    params,
  }) as unknown as Promise<InspectProjectRes>;
};

export const getComposeProjectStatusAPI = (params: GetProjectStatusReq) => {
  return request<GetProjectStatusRes>({
    url: `${BASE_API}/compose/projects/:name/status`,
    method: "get",
    params,
  }) as unknown as Promise<GetProjectStatusRes>;
};

export const upComposeProjectAPI = (data: UpProjectReq) => {
  return request({
    url: `${BASE_API}/compose/projects/:name/up`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export interface StartProjectReq {
  name: string;
  yaml_path: string;
}

export const startComposeProjectAPI = (data: StartProjectReq) => {
  return request({
    url: `${BASE_API}/compose/projects/:name/start`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const stopComposeProjectAPI = (data: StartProjectReq) => {
  return request({
    url: `${BASE_API}/compose/projects/:name/stop`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const recreateComposeProjectAPI = (data: StartProjectReq) => {
  return request({
    url: `${BASE_API}/compose/projects/:name/recreate`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const validateYamlAPI = (data: ValidateYamlReq) => {
  return request<ValidateYamlRes>({
    url: `${BASE_API}/compose/validate`,
    method: "post",
    data,
  }) as unknown as Promise<ValidateYamlRes>;
};

export interface ValidateYamlContentReq {
  yaml_content: string;
}

export const validateYamlContentAPI = (data: ValidateYamlContentReq) => {
  return request<ValidateYamlRes>({
    url: `${BASE_API}/compose/validate-content`,
    method: "post",
    data,
  }) as unknown as Promise<ValidateYamlRes>;
};

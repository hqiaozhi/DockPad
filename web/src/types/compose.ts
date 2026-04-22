export interface FileInfo {
  name: string;
  path: string;
  is_dir: boolean;
  size: number;
  mod_time: number;
}

export interface ProjectInfo {
  name: string;
  work_dir: string;
  yaml_path: string;
  status: string;
  service_count: number;
}

export interface ServiceStatus {
  name: string;
  image: string;
  status: string;
  containers: number;
}

export interface CreateFileReq {
  dir_path: string;
  file_name: string;
  content?: string;
  is_dir?: boolean;
}

export interface UpdateFileReq {
  file_path: string;
  content: string;
}

export interface DeleteFileReq {
  file_path: string;
}

export interface ListFilesReq {
  dir_path: string;
}

export interface ListFilesRes {
  files: FileInfo[];
}

export interface ReadFileReq {
  file_path: string;
}

export interface ReadFileRes {
  content: string;
}

export interface CreateProjectReq {
  name: string;
  dir_path: string;
  content?: string;
  start?: boolean;
}

export interface CreateProjectRes {
  name: string;
  yaml_path: string;
  started: boolean;
}

export interface GetProjectsRes {
  projects: ProjectInfo[];
}

export interface RemoveProjectReq {
  name: string;
  yaml_path?: string;
}

export interface DownProjectReq {
  name: string;
  yaml_path?: string;
}

export interface GetProjectLogsReq {
  name: string;
  tail?: number;
  since?: string;
}

export interface GetProjectLogsRes {
  logs: string;
}

export interface RestartProjectReq {
  name: string;
  yaml_path?: string;
}

export interface InspectProjectReq {
  name: string;
  yaml_path?: string;
}

export interface InspectProjectRes {
  name: string;
  work_dir: string;
  yaml_path: string;
  service_count: number;
  config: Record<string, unknown>;
}

export interface GetProjectStatusReq {
  name: string;
  yaml_path?: string;
}

export interface GetProjectStatusRes {
  name: string;
  status: string;
  services: ServiceStatus[];
}

export interface UpProjectReq {
  name: string;
  yaml_path: string;
}

export interface ValidateYamlReq {
  yaml_path: string;
}

export interface ValidateYamlRes {
  valid: boolean;
  errors: string[];
  warnings: string[];
}

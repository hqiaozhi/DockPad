export interface ComposeProject {
  name: string;
  dir_path?: string;
}

export interface CreateComposeReq {
  name: string;
  dir_path?: string;
}

export interface CreateComposeRes {
  project_name: string;
}

export interface GetComposeProjectsRes {
  list: string[];
}

export interface RemoveComposeReq {
  name: string;
}

export interface DownComposeReq {
  name: string;
}

export interface LogsComposeReq {
  name: string;
}

export interface LogsComposeRes {
  logs: string;
}

export interface RestartComposeReq {
  name: string;
}

export interface StartComposeReq {
  name: string;
}

export interface StopComposeReq {
  name: string;
}

export interface UpComposeReq {
  name: string;
  yaml_path: string;
}
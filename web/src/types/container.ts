export interface ContainerItem {
  id: string;
  name: string;
  image: string;
  status: string;
  ports: string;
  command: string;
}

export interface PortMapping {
  host_port: number;
  container_port: number;
  protocol: string;
}

export interface CreateContainerReq {
  image: string;
  name?: string;
  ports?: PortMapping[];
  env?: string[];
  dir?: string;
}

export interface CreateContainerRes {
  container_id: string;
}

export interface GetContainersRes {
  list: ContainerItem[];
}

export interface GetContainerRes extends ContainerItem {}

export interface ExecContainerReq {
  id: string;
  command: string[];
}

export interface ExecContainerRes {
  message: string;
}

export interface GetContainerLogsReq {
  id: string;
  tail?: string;
}

export interface GetContainerLogsRes {
  logs: string;
}

export interface RestartContainerReq {
  id: string;
}

export interface StartContainerReq {
  id: string;
}

export interface StopContainerReq {
  id: string;
}

export interface RemoveContainerReq {
  id: string;
}

export interface TerminalReq {
  sessionId: string;
}

export interface CreateTerminalReq {
  containerId: string;
}

export interface CreateTerminalRes {
  sessionId: string;
}
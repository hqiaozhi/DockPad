export interface ContainerItem {
  id: string;
  name: string;
  image: string;
  status: string;
  ports: string;
  command: string;
}

export interface EnvVar {
  key: string;
  value: string;
}

export interface PortMapping {
  host_port: number;
  host_ip: string;
  container_port: number;
  protocol: string;
}

export interface VolumeMount {
  source: string;
  destination: string;
  mode: string;
  type: string;
}

export interface CreateContainerReq {
  image: string;
  name?: string;
  command?: string[];
  work_dir?: string;
  env?: EnvVar[];
  ports?: PortMapping[];
  mounts?: VolumeMount[];
  networks?: string[];
  labels?: Record<string, string>;
  memory?: number;
  memory_swap?: number;
  cpu_count?: number;
  cpu_shares?: number;
  cpu_quota?: number;
  blkio_weight?: number;
  restart_policy?: string;
  privileged?: boolean;
  readonly_rootfs?: boolean;
  cap_add?: string[];
  cap_drop?: string[];
  group_add?: string[];
  security_opt?: string[];
  ipc_mode?: string;
  pid_mode?: string;
  uts_mode?: string;
  dns_servers?: string[];
  dns_search?: string[];
  extra_hosts?: string[];
}

export interface CreateContainerRes {
  container_id: string;
  name: string;
  warning: string;
}

export interface GetContainersRes {
  list: ContainerItem[];
}

export interface GetContainerRes {
  data: Record<string, unknown>;
}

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

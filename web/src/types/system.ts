export interface GetDockerServiceStatusRes {
  status: string;
}

export interface SystemInfo {
  server_version: string;
  kernel_version: string;
  os: string;
  architecture: string;
  cpus: number;
  total_memory: number;
  docker_root_dir: string;
  containers: number;
  running_containers: number;
  paused_containers: number;
  stopped_containers: number;
  images: number;
  volumes: number;
  networks: number;
  build_cache: number;
}

export type GetSystemInfoRes = SystemInfo;

export interface PingRes {
  success: boolean;
}

export interface GetVersionRes {
  version: string;
  api_version: string;
  min_api_version: string;
  os: string;
  arch: string;
}

export interface GetDiskUsageRes {
  layers_size: number;
  containers: number;
  images: number;
  volumes: number;
  build_cache: number;
}

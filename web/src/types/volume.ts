export interface VolumeItem {
  name: string;
  driver: string;
  mountpoint: string;
  labels?: Record<string, string>;
}

export interface CreateVolumeReq {
  name: string;
  driver?: string;
}

export interface CreateVolumeRes {
  volume_name: string;
}

export interface GetVolumesRes {
  list: VolumeItem[];
}

export interface GetVolumeRes extends VolumeItem {}

export interface RemoveVolumeReq {
  name: string;
}
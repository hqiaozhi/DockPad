import request, { BASE_API } from "./request";
import type {
  VolumeItem,
  CreateVolumeReq,
  CreateVolumeRes,
  GetVolumesRes,
  GetVolumeRes,
  RemoveVolumeReq,
} from "@/types/volume";

export const getVolumesAPI = () => {
  return request<GetVolumesRes>({
    url: `${BASE_API}/volumes`,
    method: "get",
  }) as unknown as Promise<GetVolumesRes>;
};

export const createVolumeAPI = (data: CreateVolumeReq) => {
  return request<CreateVolumeRes>({
    url: `${BASE_API}/volumes`,
    method: "post",
    data,
  }) as unknown as Promise<CreateVolumeRes>;
};

export const getVolumeAPI = (params: { name: string }) => {
  return request<GetVolumeRes>({
    url: `${BASE_API}/volumes/:name`,
    method: "get",
    params,
  }) as unknown as Promise<GetVolumeRes>;
};

export const removeVolumeAPI = (params: RemoveVolumeReq) => {
  return request({
    url: `${BASE_API}/volumes/:name`,
    method: "delete",
    params,
  }) as unknown as Promise<void>;
};

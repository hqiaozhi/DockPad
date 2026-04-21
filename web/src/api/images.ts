import request, { BASE_API } from "./request";
import type {
  ImageItem,
  GetImagesRes,
  GetImageRes,
  RemoveImageReq,
  TagImageReq,
  PullImageReq,
  PushImageReq,
  SearchImageReq,
  SearchImageRes,
} from "@/types/image";

export const getImagesAPI = () => {
  return request<GetImagesRes>({
    url: `${BASE_API}/images`,
    method: "get",
  }) as unknown as Promise<GetImagesRes>;
};

export const getImageAPI = (params: { name: string }) => {
  return request<GetImageRes>({
    url: `${BASE_API}/images/:name`,
    method: "get",
    params,
  }) as unknown as Promise<GetImageRes>;
};

export const removeImageAPI = (params: RemoveImageReq) => {
  return request({
    url: `${BASE_API}/images/:name`,
    method: "delete",
    params,
  }) as unknown as Promise<void>;
};

export const tagImageAPI = (data: TagImageReq) => {
  return request({
    url: `${BASE_API}/images/${data.name}/tag`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const pullImageAPI = (data: PullImageReq) => {
  return request({
    url: `${BASE_API}/images/pull`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const pushImageAPI = (data: PushImageReq) => {
  return request({
    url: `${BASE_API}/images/push`,
    method: "post",
    data,
  }) as unknown as Promise<void>;
};

export const searchImagesAPI = (params: SearchImageReq) => {
  return request<SearchImageRes>({
    url: `${BASE_API}/images/search`,
    method: "get",
    params,
  }) as unknown as Promise<SearchImageRes>;
};
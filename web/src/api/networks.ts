import request, { BASE_API } from "./request";
import type {
  NetworkItem,
  CreateNetworkReq,
  CreateNetworkRes,
  GetNetworksRes,
  GetNetworkRes,
  RemoveNetworkReq,
} from "@/types/network";

export const getNetworksAPI = () => {
  return request<GetNetworksRes>({
    url: `${BASE_API}/networks`,
    method: "get",
  }) as unknown as Promise<GetNetworksRes>;
};

export const createNetworkAPI = (data: CreateNetworkReq) => {
  return request<CreateNetworkRes>({
    url: `${BASE_API}/networks`,
    method: "post",
    data,
  }) as unknown as Promise<CreateNetworkRes>;
};

export const getNetworkAPI = (params: { id: string }) => {
  return request<GetNetworkRes>({
    url: `${BASE_API}/networks/:id`,
    method: "get",
    params,
  }) as unknown as Promise<GetNetworkRes>;
};

export const removeNetworkAPI = (params: RemoveNetworkReq) => {
  return request({
    url: `${BASE_API}/networks/:id`,
    method: "delete",
    params,
  }) as unknown as Promise<void>;
};

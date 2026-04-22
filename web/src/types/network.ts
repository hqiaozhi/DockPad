export interface NetworkItem {
  name: string;
  id: string;
  driver: string;
  scope: string;
  subnet: string;
  gateway: string;
}

export interface CreateNetworkReq {
  name: string;
  driver?: string;
  subnet?: string;
  gateway?: string;
}

export interface CreateNetworkRes {
  network_id: string;
}

export interface GetNetworksRes {
  list: NetworkItem[];
}

export type GetNetworkRes = NetworkItem;

export interface RemoveNetworkReq {
  id: string;
}

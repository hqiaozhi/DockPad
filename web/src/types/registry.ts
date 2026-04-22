export interface RegistryMirror {
  url: string;
  insecure: boolean;
}

export interface GetLoggedInRegistriesRes {
  list: string[];
}

export interface LoginRegistryReq {
  username: string;
  password: string;
  server_address: string;
}

export interface LogoutRegistryReq {
  server_address: string;
}

export interface RemoveRegistryMirrorReq {
  mirror: string;
}

export interface GetRegistryMirrorsRes {
  list: RegistryMirror[];
}

export interface AddRegistryMirrorsReq {
  mirrors: string[];
  insecure?: boolean;
}

export interface SetRegistryMirrorsReq {
  mirrors: RegistryMirror[];
}

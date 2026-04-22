import request, { BASE_API } from "./request";
import type {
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
    url: `${BASE_API}/images/tag`,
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

export interface ProgressDetail {
  current: number;
  total: number;
}

export interface PullProgressItem {
  id: string;
  status: string;
  progress: string;
  progressDetail?: ProgressDetail;
  error?: string;
}

export interface PushProgressItem {
  id: string;
  status: string;
  progress: string;
  progressDetail?: ProgressDetail;
  error?: string;
}

export interface GetPullProgressRes {
  status: string;
  error?: string;
  done: boolean;
  progress: PullProgressItem[];
}

export interface GetPushProgressRes {
  status: string;
  error?: string;
  done: boolean;
  progress: PushProgressItem[];
}

export const startPullImageAPI = (image: string) => {
  return request({
    url: `${BASE_API}/images/pull-start`,
    method: "post",
    data: { image },
  }) as unknown as Promise<void>;
};

export const getPullProgressAPI = (image: string) => {
  return request<GetPullProgressRes>({
    url: `${BASE_API}/images/pull-progress`,
    method: "get",
    params: { image },
  }) as unknown as Promise<GetPullProgressRes>;
};

export const cancelPullAPI = (image: string) => {
  return request({
    url: `${BASE_API}/images/pull-cancel`,
    method: "post",
    data: { image },
  }) as unknown as Promise<{ success: boolean }>;
};

export const pullImageWithProgress = (
  image: string,
  callback: {
    onProgress?: (item: PullProgressItem) => void;
    onError?: (error: string) => void;
    onDone?: () => void;
  },
) => {
  let intervalId: ReturnType<typeof setInterval> | null = null;

  const cleanup = () => {
    if (intervalId) {
      clearInterval(intervalId);
      intervalId = null;
    }
  };

  const checkProgress = async () => {
    try {
      const res = await getPullProgressAPI(image);

      if (res.status === "not_found") {
        callback.onError?.("未找到拉取任务");
        cleanup();
        return;
      }

      if (res.error) {
        callback.onError?.(res.error);
        cleanup();
        return;
      }

      if (res.progress && res.progress.length > 0) {
        const lastItem = res.progress[res.progress.length - 1];
        if (lastItem) {
          callback.onProgress?.(lastItem);
        }
      }

      if (res.done) {
        callback.onDone?.();
        cleanup();
      }
    } catch {
      callback.onError?.("获取进度失败");
      cleanup();
    }
  };

  const startPull = async () => {
    try {
      await startPullImageAPI(image);
      intervalId = setInterval(checkProgress, 1000);
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : "启动拉取失败";
      callback.onError?.(message);
      cleanup();
    }
  };

  startPull();

  return cleanup;
};

export const startPushImageAPI = (image: string) => {
  return request({
    url: `${BASE_API}/images/push-start`,
    method: "post",
    data: { image },
  }) as unknown as Promise<void>;
};

export const getPushProgressAPI = (image: string) => {
  return request<GetPushProgressRes>({
    url: `${BASE_API}/images/push-progress`,
    method: "get",
    params: { image },
  }) as unknown as Promise<GetPushProgressRes>;
};

export const cancelPushAPI = (image: string) => {
  return request({
    url: `${BASE_API}/images/push-cancel`,
    method: "post",
    data: { image },
  }) as unknown as Promise<{ success: boolean }>;
};

export const pushImageWithProgress = (
  image: string,
  callback: {
    onProgress?: (item: PushProgressItem) => void;
    onError?: (error: string) => void;
    onDone?: () => void;
  },
) => {
  let intervalId: ReturnType<typeof setInterval> | null = null;

  const cleanup = () => {
    if (intervalId) {
      clearInterval(intervalId);
      intervalId = null;
    }
  };

  const checkProgress = async () => {
    try {
      const res = await getPushProgressAPI(image);

      if (res.status === "not_found") {
        callback.onError?.("未找到推送任务");
        cleanup();
        return;
      }

      if (res.error) {
        callback.onError?.(res.error);
        cleanup();
        return;
      }

      if (res.progress && res.progress.length > 0) {
        const lastItem = res.progress[res.progress.length - 1];
        if (lastItem) {
          callback.onProgress?.(lastItem);
        }
      }

      if (res.done) {
        callback.onDone?.();
        cleanup();
      }
    } catch {
      callback.onError?.("获取进度失败");
      cleanup();
    }
  };

  const startPush = async () => {
    try {
      await startPushImageAPI(image);
      intervalId = setInterval(checkProgress, 1000);
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : "启动推送失败";
      callback.onError?.(message);
      cleanup();
    }
  };

  startPush();

  return cleanup;
};

export const searchImagesAPI = (params: SearchImageReq) => {
  return request<SearchImageRes>({
    url: `${BASE_API}/images/search`,
    method: "get",
    params,
  }) as unknown as Promise<SearchImageRes>;
};

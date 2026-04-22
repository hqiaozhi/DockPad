export interface ImageItem {
  repository: string;
  tag: string;
  image_id: string;
  size: string;
  created: string;
}

export interface ImageSearchItem {
  name: string;
  star_count: number;
  is_official: boolean;
  description: string;
}

export interface GetImagesRes {
  list: ImageItem[];
}

export interface GetImageRes {
  data: Record<string, unknown>;
}

export interface RemoveImageReq {
  name: string;
}

export interface TagImageReq {
  name: string;
  target: string;
}

export interface PullImageReq {
  image: string;
}

export interface PushImageReq {
  image: string;
}

export interface SearchImageReq {
  repository: string;
}

export interface SearchImageRes {
  list: ImageSearchItem[];
}

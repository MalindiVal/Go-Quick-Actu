import type { ApiResult, VideosResponse } from "../types";

export interface IVideoDAO {
  latest(hours?: number, limit?: number): Promise<ApiResult<VideosResponse>>;
}

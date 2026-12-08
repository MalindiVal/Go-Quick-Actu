import type { ApiResult, SocialTrendingResponse, TrendingResponse } from "../types";

export interface ITrendingDAO {
  press(hours?: number, limit?: number): Promise<ApiResult<TrendingResponse>>;
  social(): Promise<ApiResult<SocialTrendingResponse>>;
}

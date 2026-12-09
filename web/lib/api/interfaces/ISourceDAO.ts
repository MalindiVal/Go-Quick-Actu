import type { ApiResult, SourcesResponse, TopicsResponse } from "../types";

export interface ISourceDAO {
  getAll(): Promise<ApiResult<SourcesResponse>>;
  getTopics(): Promise<ApiResult<TopicsResponse>>;
}

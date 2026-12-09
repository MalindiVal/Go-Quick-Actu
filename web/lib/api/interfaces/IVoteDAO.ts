import type { ApiResult, VotesResponse } from "../types";

export interface IVoteDAO {
  laws(query?: string, limit?: number): Promise<ApiResult<VotesResponse>>;
}

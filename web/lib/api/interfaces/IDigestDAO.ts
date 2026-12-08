import type { ApiResult, Edition } from "../types";

export interface IDigestDAO {
  get(edition: string, date?: string): Promise<ApiResult<Edition>>;
}

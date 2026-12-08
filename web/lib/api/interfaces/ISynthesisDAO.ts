import type { ApiResult, SynthesisResponse, TopicSynthesis } from "../types";

export interface ISynthesisDAO {
  byKeyword(keyword: string): Promise<ApiResult<SynthesisResponse>>;
  byTopic(topic: string, hours: number): Promise<ApiResult<TopicSynthesis>>;
}

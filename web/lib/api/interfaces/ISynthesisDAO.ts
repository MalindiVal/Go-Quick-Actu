import type { ApiResult, CountrySynthesis, SynthesisResponse, TopicSynthesis } from "../types";

export interface ISynthesisDAO {
  byKeyword(keyword: string): Promise<ApiResult<SynthesisResponse>>;
  byTopic(topic: string, hours: number): Promise<ApiResult<TopicSynthesis>>;
  byCountry(country: string, hours: number): Promise<ApiResult<CountrySynthesis>>;
}

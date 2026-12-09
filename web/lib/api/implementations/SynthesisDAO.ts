import type { ISynthesisDAO } from "../interfaces/ISynthesisDAO";
import type { CountrySynthesis, SynthesisResponse, TopicSynthesis } from "../types";
import { BaseDAO } from "./BaseDAO";

// Une synthèse coûte un appel au modèle : on la garde 15 minutes.
const REVALIDATE = 900;

export class SynthesisDAO extends BaseDAO implements ISynthesisDAO {
  private readonly action = "/synthesis";

  byKeyword(keyword: string) {
    return this.read<SynthesisResponse>(this.action, { params: { keyword }, revalidate: REVALIDATE });
  }

  byTopic(topic: string, hours: number) {
    return this.read<TopicSynthesis>(this.action + "/topic", { params: { topic, hours }, revalidate: REVALIDATE });
  }

  byCountry(country: string, hours: number) {
    return this.read<CountrySynthesis>(this.action + "/country", { params: { country, hours }, revalidate: REVALIDATE });
  }
}

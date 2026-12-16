import type { ISynthesisDAO } from "../interfaces/ISynthesisDAO";
import type { CountrySynthesis, SynthesisResponse, TopicSynthesis } from "../types";
import { BaseDAO } from "./BaseDAO";

// L'API garde elle-même les synthèses et les renouvelle en arrière-plan :
// un cache court ici suffit, et laisse voir vite la nouvelle version.
const REVALIDATE = 60;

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

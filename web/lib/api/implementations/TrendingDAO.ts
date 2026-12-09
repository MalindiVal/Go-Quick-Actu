import type { ITrendingDAO } from "../interfaces/ITrendingDAO";
import type { SocialTrendingResponse, TrendingResponse } from "../types";
import { BaseDAO } from "./BaseDAO";

export class TrendingDAO extends BaseDAO implements ITrendingDAO {
  private readonly action = "/trending";

  // Les tendances se calculent sans appel au modèle : 5 minutes suffisent.
  press(hours = 24, limit = 15) {
    return this.read<TrendingResponse>(this.action, { params: { hours, limit }, revalidate: 300 });
  }

  // L'API garde elle-même les tendances des plateformes 10 minutes.
  social() {
    return this.read<SocialTrendingResponse>(this.action + "/social", { revalidate: 600 });
  }
}

import type { IFactCheckDAO } from "../interfaces/IFactCheckDAO";
import type { FactChecksResponse } from "../types";
import { BaseDAO } from "./BaseDAO";

export class FactCheckDAO extends BaseDAO implements IFactCheckDAO {
  private readonly action = "/factchecks";

  latest(hours = 168, limit = 20) {
    return this.read<FactChecksResponse>(this.action, { params: { hours, limit }, revalidate: 300 });
  }

  // Gardé aussi longtemps que la synthèse du même sujet.
  byKeyword(keyword: string, limit = 6) {
    return this.read<FactChecksResponse>(this.action, { params: { keyword, limit }, revalidate: 900 });
  }
}

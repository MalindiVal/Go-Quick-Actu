import type { ApiResult, FactChecksResponse } from "../types";

export interface IFactCheckDAO {
  // Dernières vérifications des sources de fact-checking.
  latest(hours?: number, limit?: number): Promise<ApiResult<FactChecksResponse>>;
  // Vérifications sur un sujet (30 derniers jours), avec les verdicts
  // Google Fact Check si l'API a sa clé.
  byKeyword(keyword: string, limit?: number): Promise<ApiResult<FactChecksResponse>>;
}

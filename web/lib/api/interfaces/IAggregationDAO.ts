import type { AggregateResponse, ApiResult } from "../types";

export interface IAggregationDAO {
  // Lance une agrégation avec la clé d'admin (ADMIN_API_KEY). Statuts :
  // 202 lancée, 409 déjà en cours, 401 ou 503 clé refusée.
  start(apiKey: string): Promise<ApiResult<AggregateResponse>>;
}

import { ApiError } from "../ApiError";
import type { ApiResponse, IAPIClient, RequestOptions } from "../interfaces/IAPIClient";
import type { ApiResult } from "../types";

// 
/**
 * Base des DAO : transforme les erreurs du client en ApiResult, pour que
 * les pages affichent l'erreur au lieu de planter.
 */
export abstract class BaseDAO {
  constructor(protected readonly client: IAPIClient) {}

  protected read<T>(endpoint: string, options?: RequestOptions): Promise<ApiResult<T>> {
    return this.result(this.client.Request<T>("GET", endpoint, undefined, options));
  }

  protected send<T>(endpoint: string, body?: unknown, options?: RequestOptions): Promise<ApiResult<T>> {
    return this.result(this.client.Request<T>("POST", endpoint, body, options));
  }

  private async result<T>(call: Promise<ApiResponse<T>>): Promise<ApiResult<T>> {
    try {
      const { status, data } = await call;
      return { ok: true, status, data };
    } catch (e) {
      if (e instanceof ApiError) return { ok: false, status: e.status, error: e.message };
      return { ok: false, status: 0, error: e instanceof Error ? e.message : "Erreur inconnue" };
    }
  }
}

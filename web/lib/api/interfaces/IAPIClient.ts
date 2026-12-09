export type QueryParams = Record<string, string | number | boolean | undefined>;

export type RequestOptions = {
  // Paramètres de l'URL ; les valeurs undefined ou vides sont ignorées.
  params?: QueryParams;
  headers?: Record<string, string>;
  // GET seulement : durée (secondes) pendant laquelle Next garde la réponse
  // en cache. Sans valeur, la réponse n'est pas mise en cache.
  revalidate?: number;
};

export type HttpMethod = "GET" | "POST" | "PUT" | "DELETE";

export type ApiResponse<T> = { status: number; data: T };

// Accès HTTP à l'API Go. Get, Post, Put et Delete renvoient le corps JSON
// de la réponse ; Request renvoie aussi son statut. Toutes lèvent une
// ApiError (statut et message de l'API) si l'appel échoue.
export interface IAPIClient {
  readonly baseUrl: string;
  Request<T>(method: HttpMethod, endpoint: string, body?: unknown, options?: RequestOptions): Promise<ApiResponse<T>>;
  Get<T>(endpoint: string, options?: RequestOptions): Promise<T>;
  Post<T>(endpoint: string, body?: unknown, options?: RequestOptions): Promise<T>;
  Put<T>(endpoint: string, body?: unknown, options?: RequestOptions): Promise<T>;
  Delete<T>(endpoint: string, options?: RequestOptions): Promise<T>;
}

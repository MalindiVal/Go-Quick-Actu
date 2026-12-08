import { ApiError } from "../ApiError";
import type { ApiResponse, HttpMethod, IAPIClient, QueryParams, RequestOptions } from "../interfaces/IAPIClient";

export class APIClient implements IAPIClient {
  public readonly baseUrl: string;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl.replace(/\/+$/, "");
  }

  public async Get<T>(endpoint: string, options?: RequestOptions): Promise<T> {
    return (await this.Request<T>("GET", endpoint, undefined, options)).data;
  }

  public async Post<T>(endpoint: string, body?: unknown, options?: RequestOptions): Promise<T> {
    return (await this.Request<T>("POST", endpoint, body, options)).data;
  }

  public async Put<T>(endpoint: string, body?: unknown, options?: RequestOptions): Promise<T> {
    return (await this.Request<T>("PUT", endpoint, body, options)).data;
  }

  public async Delete<T>(endpoint: string, options?: RequestOptions): Promise<T> {
    return (await this.Request<T>("DELETE", endpoint, undefined, options)).data;
  }

  private buildUrl(endpoint: string, params?: QueryParams): string {
    const url = `${this.baseUrl}/${endpoint.replace(/^\/+/, "")}`;
    const query = new URLSearchParams();
    for (const [key, value] of Object.entries(params ?? {})) {
      if (value !== undefined && value !== "") query.set(key, String(value));
    }
    const qs = query.toString();
    return qs ? `${url}?${qs}` : url;
  }

  public async Request<T>(method: HttpMethod, endpoint: string, body?: unknown, options: RequestOptions = {}): Promise<ApiResponse<T>> {
    const headers: Record<string, string> = { Accept: "application/json", ...options.headers };
    const init: RequestInit & { next?: { revalidate: number } } = { method, headers };

    if (body !== undefined) {
      if (body instanceof FormData || body instanceof URLSearchParams) {
        init.body = body;
      } else {
        headers["Content-Type"] = "application/json";
        init.body = JSON.stringify(body);
      }
    }
    // Seules les lectures sont mises en cache ; une écriture part toujours.
    if (method === "GET" && options.revalidate !== undefined) init.next = { revalidate: options.revalidate };
    else init.cache = "no-store";

    let response: Response;
    try {
      response = await fetch(this.buildUrl(endpoint, options.params), init);
    } catch {
      throw new ApiError(0, `L'API ne répond pas. Vérifie qu'elle tourne sur ${this.baseUrl}.`);
    }

    const data: unknown = await response.json().catch(() => null);
    if (!response.ok) {
      throw new ApiError(response.status, errorMessage(data) ?? `Erreur ${response.status}`);
    }
    return { status: response.status, data: data as T };
  }
}

// L'API Go renvoie ses erreurs sous la forme {"error": "..."}.
function errorMessage(data: unknown): string | undefined {
  if (data && typeof data === "object") {
    for (const key of ["error", "message", "detail"]) {
      const value = (data as Record<string, unknown>)[key];
      if (typeof value === "string" && value) return value;
    }
  }
  return undefined;
}

// Client de l'API Go. Appelé uniquement côté serveur (Server Components et
// Server Actions) : API_URL n'est jamais exposée au navigateur, et l'API
// n'a pas besoin de CORS.
//
//   import { api } from "@/lib/api";
//   const res = await api.digests.get("matin");
//   if (res.ok) res.data.stories;

import { AggregationDAO } from "./implementations/AggregationDAO";
import { APIClient } from "./implementations/APIClient";
import { DigestDAO } from "./implementations/DigestDAO";
import { FactCheckDAO } from "./implementations/FactCheckDAO";
import { SourceDAO } from "./implementations/SourceDAO";
import { SynthesisDAO } from "./implementations/SynthesisDAO";
import { TrendingDAO } from "./implementations/TrendingDAO";
import { VideoDAO } from "./implementations/VideoDAO";

export * from "./types";
export { ApiError } from "./ApiError";
export type { IAPIClient } from "./interfaces/IAPIClient";

export const API_URL = process.env.API_URL ?? "http://localhost:8080";

const client = new APIClient(API_URL);

export const api = {
  digests: new DigestDAO(client),
  syntheses: new SynthesisDAO(client),
  sources: new SourceDAO(client),
  trending: new TrendingDAO(client),
  videos: new VideoDAO(client),
  factchecks: new FactCheckDAO(client),
  aggregation: new AggregationDAO(client),
};

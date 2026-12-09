import { AggregationDAO } from "./implementations/AggregationDAO";
import { APIClient } from "./implementations/APIClient";
import { createReadApi } from "./readApi";

export * from "./types";
export { ApiError } from "./ApiError";
export type { IAPIClient } from "./interfaces/IAPIClient";
export type { ReadApi } from "./readApi";

export const API_URL = process.env.API_URL ?? "http://localhost:8080";

const client = new APIClient(API_URL);

export const api = {
  ...createReadApi(client),
  aggregation: new AggregationDAO(client),
};

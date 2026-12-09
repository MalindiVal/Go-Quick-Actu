import type { IAggregationDAO } from "../interfaces/IAggregationDAO";
import type { AggregateResponse } from "../types";
import { BaseDAO } from "./BaseDAO";

export class AggregationDAO extends BaseDAO implements IAggregationDAO {
  start(apiKey: string) {
    return this.send<AggregateResponse>("/aggregate", undefined, { headers: { "X-API-Key": apiKey } });
  }
}

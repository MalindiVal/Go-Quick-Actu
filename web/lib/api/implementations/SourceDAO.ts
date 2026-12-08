import type { ISourceDAO } from "../interfaces/ISourceDAO";
import type { SourcesResponse, TopicsResponse } from "../types";
import { BaseDAO } from "./BaseDAO";

// Sources et types d'actualité ne changent qu'au redémarrage de l'API.
const REVALIDATE = 3600;

export class SourceDAO extends BaseDAO implements ISourceDAO {
  getAll() {
    return this.read<SourcesResponse>("/sources", { revalidate: REVALIDATE });
  }

  getTopics() {
    return this.read<TopicsResponse>("/topics", { revalidate: REVALIDATE });
  }
}

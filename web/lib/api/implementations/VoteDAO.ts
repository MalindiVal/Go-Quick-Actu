import type { IVoteDAO } from "../interfaces/IVoteDAO";
import type { VotesResponse } from "../types";
import { BaseDAO } from "./BaseDAO";

export class VoteDAO extends BaseDAO implements IVoteDAO {
  // L'API relit les votes toutes les 6 heures.
  laws(query = "", limit = 30) {
    return this.read<VotesResponse>("/votes", { params: { q: query, limit }, revalidate: 3600 });
  }
}

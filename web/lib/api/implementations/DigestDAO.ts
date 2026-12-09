import type { IDigestDAO } from "../interfaces/IDigestDAO";
import type { Edition } from "../types";
import { BaseDAO } from "./BaseDAO";

export class DigestDAO extends BaseDAO implements IDigestDAO {
  private readonly action = "/digest";

  // Les éditions planifiées ne changent plus une fois générées ; le direct
  // est régénéré par l'API toutes les quelques minutes.
  get(edition: string, date?: string) {
    return this.read<Edition>(this.action, { params: { edition, date }, revalidate: edition === "direct" ? 60 : 300 });
  }
}
